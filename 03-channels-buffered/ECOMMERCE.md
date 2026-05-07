# 03 — Buffered Channels · E-Commerce

## Scenario: Page-view + add-to-cart analytics ingest

Your storefront fires an event for every page view, every product impression, every add-to-cart. At Black Friday these spike to **50k events/sec for 30 seconds**, then settle back to 2k/sec. The downstream is your analytics pipeline (Snowflake / BigQuery / ClickHouse), which ingests in batches at a steady ~5k/sec.

You don't want page-view tracking to *ever* slow down a product page render — but you also can't spawn 50k goroutines per second.

## Pattern fit

A buffered channel between the HTTP handlers (producers) and the analytics flusher (consumer) absorbs the burst:

```go
const bufferSize = 200_000   // ~4s of burst headroom at 50k/s
events := make(chan AnalyticsEvent, bufferSize)

// Producer: HTTP handler
func trackPageView(w http.ResponseWriter, r *http.Request) {
    select {
    case events <- buildEvent(r):
    default:
        // buffer full → drop + increment "dropped_events" metric
    }
}

// Consumer: batch flusher (lesson 03 exercise pattern)
go flusher(events, 1000)
```

Capacity here is a **deliberate** number tied to expected burst duration × producer rate. It is not "100 just because."

## Why buffered, not unbuffered

- Page rendering must not block on analytics — unbuffered would couple them.
- 50k synchronous handoffs per second saturates scheduler latency; buffering lets the handler return in microseconds.

## Why bounded, not unbounded (`make(chan T)` + slice queue)

- Unbounded = OOM during a true outage of the downstream. Bounded + drop policy = your storefront stays up; analytics loses some events. That trade-off is correct for analytics.

## Pitfalls in this scenario

- **`len(events)` for monitoring is racy** but fine as a Prometheus gauge — the exact value doesn't matter, only the trend.
- **Buffering hides leaks**: a hung flusher does not block producers, so you'll only notice when the buffer overflows. Always alert on `len(ch) / cap(ch) > 0.8`.
- **Pick the right drop policy**: drop-newest (above), drop-oldest (rotate the buffer), or block (back-pressure all the way to the user). For analytics: drop. For payment events: never drop — that's a job for a durable queue, not a channel.

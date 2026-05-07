# 22 — Heartbeat · E-Commerce

## Scenario: Long-running nightly catalog reindex

Every night at 02:00 you reindex the entire catalog (~2M products) into OpenSearch. The job takes 20–40 minutes. Sometimes — rarely — it deadlocks on a poison row, or a partner's image-fetch hangs and freezes a worker. You only find out the next morning when search results are stale.

You want a way to tell *while it's running* whether the indexer is **making progress** vs **looping doing nothing** vs **stuck**.

## Pattern fit

A heartbeat goroutine emits a "still alive, processed N more" pulse every few seconds. A watchdog (or your test harness, or Prometheus) consumes pulses and pages if none arrive for too long:

```go
func ReindexCatalog(ctx context.Context, hb chan<- Pulse) error {
    rows := streamProducts(ctx)
    for p := range rows {
        if err := indexer.Upsert(ctx, p); err != nil { return err }

        select {
        case hb <- Pulse{SKU: p.SKU, Total: counter.Inc()}:
        default:                       // no listener — drop, don't block
        }
    }
    return nil
}

// Watchdog
go func() {
    timeout := time.NewTimer(30 * time.Second)
    for {
        select {
        case <-hb:
            timeout.Reset(30 * time.Second)
        case <-timeout.C:
            alerter.Page("reindex stalled")
            return
        }
    }
}()
```

The drop-on-no-listener pattern (`select` with `default`) is the production answer — your reindexer must not block on a missing watcher.

## Other commerce heartbeats

- **Order export** to a 3rd party — emit a pulse per order so a watchdog can detect a hung HTTP call to their API.
- **Webhook retry worker** — pulse on each delivery attempt; no pulse for 60s = workers are wedged.
- **Payment reconciliation job** — pulse per processed batch.
- **Bulk inventory sync** — pulse with running totals.
- **Streaming Kafka consumer** — pulse on lag-update so an external watchdog catches "stopped consuming."

## Heartbeat vs metrics gauge

A Prometheus counter (`reindex_rows_processed`) does almost the same job — alert on `rate(...) == 0 for 1m`. So when does heartbeat-on-channel beat that?

- **Tests**: a unit test can `<-hb` to assert progress without scraping Prometheus.
- **In-process watchdogs**: a sibling goroutine that restarts the worker on stall.
- **Distributed-systems analogs**: leader-election ticks, kubelet probes — same shape, different scale.

For prod monitoring, also export a Prometheus gauge. Heartbeat channels are for code that wants to *react* to liveness, not just dashboard it.

## Pitfalls in this scenario

- **`time.Tick(d)` leaks** — it has no Stop. Use `time.NewTicker` + `defer ticker.Stop()`.
- **Heartbeats and results on the same channel** — don't merge them. Consumers can't distinguish "I'm alive" from "here's a result."
- **Period choice**: 100ms is noise. 5min is bad detection. Match to work-unit size (1 pulse / 100 products = visible progress on a 2M reindex).
- **Drop policy**: never block the worker on emitting a pulse. Use `select` with `default`. The watchdog might be down — your real work must not be.
- **Pulse content**: an empty `struct{}` pulse just says "alive." Adding a count or last SKU lets you also see *progress rate* without needing extra metrics.

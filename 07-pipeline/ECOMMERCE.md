# 07 — Pipeline · E-Commerce

## Scenario: Inbound product feed from a marketplace partner

A 3rd-party seller (e.g. Shopify app, Amazon SP-API, Faire) delivers a JSONL feed of product updates: ~500k lines, mixed languages, mixed currencies. Before any of it touches your catalog you need:

1. **parse** JSONL → `RawProduct`
2. **validate** required fields, SKU format, image URLs
3. **enrich** — translate description, convert price to USD, attach category from your taxonomy
4. **store** — upsert into your catalog DB

Each stage is a different speed: parse is CPU-bound + fast, translate is I/O-bound + slow, store is I/O-bound + batched.

## Pattern fit

Each stage is a `func(<-chan In) <-chan Out` running in its own goroutine. Channels carry both data and back-pressure:

```go
raw      := readJSONL(ctx, s3Object)            // generator (lesson 06)
parsed   := Parse(ctx, raw)
valid    := Validate(ctx, parsed)
enriched := Enrich(ctx, valid)                   // calls translation API
stored   := Store(ctx, enriched)                 // batches into upserts

for r := range stored {
    metrics.RecordIngestResult(r)
}
```

A slow translation API naturally throttles the parser — no queues to size, no rate limiters to tune. Back-pressure is free.

## Why a pipeline (not a single big function)

- **Stages overlap**: while row 50k is being translated, row 50.1k is being parsed. CPU and network saturate together.
- **Per-stage observability**: stage latency histograms tell you exactly where the bottleneck is.
- **Replaceable stages**: tomorrow you swap `Translate` for an in-house model — only that stage changes.

## Pitfalls in this scenario

- **Errors have no home in `<-chan T`**. Use `Result[T]{Value, Err}` or pair every stage with an error channel — translation will fail on some rows and you must keep going.
- **A stuck `Store` (DB outage) freezes the whole pipeline**. That is correct back-pressure but looks like a hang. Add per-stage gauges (`len(ch)`) and a timeout/circuit-breaker around the upsert.
- **Each stage must close its output channel** when its input drains. Forget once → consumer ranges forever, your import never finishes.
- **In-flight rows on cancellation**: when ctx cancels, every stage must stop sending and close. The exercise pattern handles this cleanly.

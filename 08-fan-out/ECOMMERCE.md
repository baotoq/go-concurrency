# 08 — Fan-Out · E-Commerce

## Scenario: Resizing 100k product images for a new responsive layout

Merchandising uploaded 100k product images at 4000×4000. The storefront needs every one of them at 5 sizes (thumb / small / medium / large / zoom). Each resize is ~150ms of CPU work and writes to S3.

Sequential: 100k × 5 × 150ms ≈ **20 hours**. Unbounded goroutines: OOM, S3 throttling. You want a **fixed pool of N workers** sized to your CPU cores or your S3 PutObject rate budget.

## Pattern fit

Fan-out distributes one input channel to N workers. Each image lands on exactly one worker:

```go
images := imagesToResize(ctx)              // generator
done := FanOut(images, runtime.NumCPU(), func(img Image) Result {
    return resizeAndUpload(ctx, img)       // CPU + S3
})
for r := range done {
    if r.Err != nil { log.Warn("resize failed", "sku", r.SKU, "err", r.Err) }
}
```

Worker count = `NumCPU()` for CPU-bound resize. For pure I/O (e.g. signing image URLs against a partner CDN), you'd raise N to ~50–200 since each worker spends most of its time waiting.

## Other commerce fan-out workloads

- **Shipping rate quotes**: query 8 carriers (UPS, FedEx, USPS, …) per order — each is an HTTP call, fan-out cuts latency to the slowest carrier instead of the sum.
- **Search index ingestion**: parallel writes to OpenSearch/Algolia.
- **Webhook dispatch**: fan out to N subscribers per event.
- **Recommendation pre-compute**: per-user "similar items" generated nightly across millions of users.

## Pitfalls in this scenario

- **Output order is lost**. If the resize result must keep input order (e.g. a paginated preview), tag each item with an index and reorder at the consumer.
- **Output close must wait for all N workers**: use `sync.WaitGroup` (lesson 12). A naive `defer close(out)` from the first worker that exits closes the channel while siblings are still sending → panic.
- **Slow consumer = idle workers**. If your S3 result writer is single-threaded and slow, all N workers stall waiting to send. That looks like a hang.
- **Worker count is not "more is better"**: 200 CPU workers on an 8-core box thrashes. Match N to the bottleneck resource.

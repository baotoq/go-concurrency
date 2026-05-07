# 18 — Semaphore · E-Commerce

## Scenario: Bounding parallel calls to a partner API

You sync product data nightly with a 3rd-party catalog provider. Their API quota: **10 concurrent requests**. You have 80,000 SKUs to sync. You want each sync goroutine to look like normal sequential code — `Acquire`, do the call, `Release` — without standing up a worker pool just for this one job.

## Pattern fit

A semaphore gates *inline* parallel work with a hard cap. The caller's own goroutine does the work; permits limit how many run at once.

```go
sem := NewSemaphore(10)        // partner allows 10 concurrent

var wg sync.WaitGroup
for _, sku := range skus {
    sku := sku
    wg.Add(1)
    go func() {
        defer wg.Done()
        sem.Acquire()
        defer sem.Release()
        partner.Sync(ctx, sku)     // at most 10 of these run concurrently
    }()
}
wg.Wait()
```

This shape is invisible to the partner — they see exactly 10 parallel calls. To us, it's "go-and-Acquire" sprinkled inline. No separate pool to maintain.

## Other commerce semaphore use cases

- **Database connection cap** beyond `DB.SetMaxOpenConns` — gating *callers*, not connections (e.g. limiting bulk imports to 5 parallel writers regardless of pool size)
- **CPU-bound parallelism cap**: bounding parallel `image.Decode` to `runtime.NumCPU()` even when many requests want to decode at once
- **PSP idempotency cap**: never more than 5 parallel calls for the same merchant account to avoid stripe rate limits
- **File descriptor budget**: cap parallel S3 uploads when you also have many open DB cursors

## Worker pool (lesson 17) vs Semaphore

- **Pool**: persistent workers, you submit jobs to a queue. Best when work arrives over time.
- **Semaphore**: callers do the work themselves; permits cap parallelism. Best when you have a list of tasks and want straight-line code.

For nightly batch syncs you have the full task list up front → semaphore + WaitGroup is the lighter pattern.

## Pitfalls in this scenario

- **Forgetting `Release`**: a panic between `Acquire` and `Release` consumes a permit forever. After a few panics you're at 0 permits and the whole sync hangs. **Always `defer sem.Release()`**.
- **Unbalanced Release**: calling Release without holding a permit eventually overflows (or in this channel-based impl, blocks). Don't.
- **Per-call semaphore**: `NewSemaphore(10)` inside a function is useless — every call gets its own counter. Make `sem` package-level or pass it in.
- **No timeout / cancellation**: a hung partner endpoint pins all 10 permits. Pair `Acquire` with `ctx`-aware semantics, or use `golang.org/x/sync/semaphore` which has `Acquire(ctx, n)`. Or use `TryAcquire` + skip-and-retry-later for non-blocking semantics.
- **Permit count is a contract with the *partner***, not a guess — pick it from their docs, not your gut.

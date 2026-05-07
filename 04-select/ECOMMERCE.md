# 04 — Select · E-Commerce

## Scenario: Product-detail-page (PDP) data fetch with timeout

The PDP needs:

- **product details** (Postgres, ~5ms p99)
- **personalized recommendations** (ML service, ~80ms p99, but flaky — sometimes 2s)
- **inventory count** (Redis, ~2ms p99)

If recommendations are slow, you want to **render the page anyway** with a default "Top sellers" fallback. The page must not exceed a 150ms render budget.

## Pattern fit

`select` is the only way to compose "give me whichever finishes first, and bail out if the budget expires."

```go
func fetchRecommendations(ctx context.Context, userID string) []Product {
    out := make(chan []Product, 1)
    go func() { out <- mlClient.Personalize(ctx, userID) }()

    select {
    case recs := <-out:
        return recs
    case <-time.After(50 * time.Millisecond):
        return defaultTopSellers()      // graceful degradation
    case <-ctx.Done():
        return defaultTopSellers()      // request canceled by client
    }
}
```

Three real-world wins from `select`:

1. **Timeout** (`time.After`) — bound the budget.
2. **Cancellation** (`ctx.Done`) — propagate when the user navigated away.
3. **Multiplex** results from N parallel fetches.

## Other places `select` shows up in commerce

- **Cart merge**: race "load from session" vs "load from logged-in DB cart" — whichever returns first wins, the other gets reconciled async.
- **CDN warm-up**: try the regional cache, fall back to origin after 30ms.
- **Coupon validation**: wait for promo-engine OR a hard 100ms timeout.

## Pitfalls in this scenario

- **`time.After` in a hot loop leaks timers**. The PDP fires this on every request — fine. But a goroutine that loops calling `time.After` per iteration accumulates timers until they fire. Use `time.NewTimer` + `Reset` for hot paths.
- **Don't drain the loser**: you fire `out <- ...` once — if the timeout wins and you never read from `out`, the goroutine still completes (channel is buffered with cap 1). If it were unbuffered, the goroutine would block forever → leak.
- **Random tiebreak**: if both recommendations arrive *and* the timer fires in the same scheduler tick, Go picks one at random. That's correct for this case but surprises people the first time.

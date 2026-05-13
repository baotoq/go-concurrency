# 25 — Rate Limiter (Token Bucket)

## What
A **token bucket** allows up to `rate` events per `per` window, with a burst capacity of `rate` (you can spend the whole bucket at once if it's full). Refills at a constant trickle of `per / rate` per token.

```go
lim := NewLimiter(10, time.Second) // 10/sec, burst 10
if lim.Allow() {
    // proceed
} else {
    // rate limited
}
defer lim.Stop()
```

## Why
Most rate-limiting needs are bursty-but-bounded — APIs, scraping, DB writes. Token bucket admits short bursts (good UX) while enforcing the average rate. Compare to a fixed-window counter (rejects after N/window, ugly cliff edges) or a leaky bucket (smooth output, no burst).

## When to use
- Outbound calls to a partner API with a quota
- Client-side throttling of background sync jobs
- Per-tenant fairness on a shared worker pool
- Anything that must stay under N/sec on average

## Built from
- Buffered channel of `struct{}` as the **bucket** (lesson 03, 18)
- `time.NewTicker` to refill (lesson 22)
- `select` with `default` for non-blocking `Allow` (lesson 04, 22)

## Pitfalls
- **Capacity vs rate are different things.** Burst = bucket capacity. Average rate = refill speed. They happen to be equal in the simplest design but don't have to be.
- **Refill goroutine leaks** without `Stop()`. Always pair `NewLimiter` with `defer lim.Stop()` (or call it on shutdown).
- **Token grant ≠ work done.** `Allow()` says "you may proceed"; it does not measure how long the work took. For concurrency caps, use a semaphore (lesson 18) instead.
- **Single-process limiter only.** Coordinating across processes needs Redis / a shared store.

## Run it
```bash
go run ./25-rate-limiter/example
```

## Exercise
Implement `Limiter` in [25-rate-limiter/exercise/exercise.go](25-rate-limiter/exercise/exercise.go):

```go
type Limiter struct { /* unexported */ }
func NewLimiter(rate int, per time.Duration) *Limiter
func (l *Limiter) Allow() bool
func (l *Limiter) Stop()
```

- `NewLimiter(rate, per)` starts a refill goroutine that adds one token every `per / rate`. Bucket starts full (capacity `rate`).
- `Allow()` returns `true` and consumes a token if one is available, else `false` (non-blocking).
- `Stop()` shuts the refill goroutine down.

```bash
go test -race ./25-rate-limiter/exercise/...
```

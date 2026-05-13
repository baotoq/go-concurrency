# 26 — Circuit Breaker

## What
A wrapper around a callable that **trips open** after `threshold` consecutive failures, **refuses calls** while open (returning `ErrOpen` instantly), and after a `cooldown` enters **half-open** to let exactly one probe through. If the probe succeeds, close back to normal; if it fails, re-open and restart the cooldown.

```go
b := NewBreaker(5, 30*time.Second)
err := b.Call(func() error {
    return paymentAPI.Charge(ctx, amt)
})
if errors.Is(err, ErrOpen) {
    // fail fast — provider is known-broken right now
}
```

## Why
When a downstream is down, blindly retrying makes things worse: you exhaust your own threads, your timeouts spike, your retries amplify load on the dying service. The breaker shifts cost: while the downstream is broken, **you stop sending traffic** and fail fast at the caller. When it recovers, you find out with one probe, not a thundering herd.

## Three states
| State | Behavior |
|---|---|
| **closed** (normal) | calls go through; count consecutive failures |
| **open** | calls return `ErrOpen` immediately; no `fn` invocation |
| **half-open** | one probe allowed; success → closed, failure → open |

The transition `open → half-open` is **time-based**: once `cooldown` has elapsed since the open transition, the next `Call` becomes the probe.

## When to use
- Outbound calls to a flaky/slow partner API
- Database calls during failover windows
- Anywhere "fail fast" beats "retry blindly"

## Pitfalls
- **Half-open allows only ONE probe.** If you allow N concurrent probes you've reinvented the herd. The classic implementation uses a mutex around the state transition.
- **`Call` must hold the lock briefly** — only during state read + transition. Holding it during `fn` serializes all callers. Capture the state, release the lock, run `fn`, re-acquire to update.
- **Granularity**: one breaker per downstream, not one global. A breaker shared between "users service" and "payments service" trips on the wrong signal.
- **`cooldown` is not a backoff**. If you want exponential, layer it on top: track consecutive opens and grow the cooldown.

## Built from
- `sync.Mutex` for state transitions (lesson 13)
- `time.Now()` / `time.Since()` for cooldown bookkeeping
- Sentinel errors via `errors.Is` (`ErrOpen`)

## Run it
```bash
go run ./26-circuit-breaker/example
```

## Exercise
Implement `Breaker` in [26-circuit-breaker/exercise/exercise.go](26-circuit-breaker/exercise/exercise.go):

```go
type Breaker struct { /* unexported */ }
func NewBreaker(threshold int, cooldown time.Duration) *Breaker
func (b *Breaker) Call(fn func() error) error
```

- Starts **closed**.
- After `threshold` consecutive `fn` failures, transition to **open**.
- While open and within `cooldown`, return `ErrOpen` without calling `fn`.
- After cooldown, the next `Call` becomes a probe (**half-open**): success → closed (failures = 0); failure → open with refreshed `openedAt`.
- A success in **closed** resets the failure counter.

```bash
go test -race ./26-circuit-breaker/exercise/...
```

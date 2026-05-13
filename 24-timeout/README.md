# 24 — Timeout

## What
Bound a function call's wall-clock duration. If `fn` hasn't returned within `d`, the caller gives up and gets back `(zero, ErrTimeout)`. The goroutine running `fn` is **not** killed (Go can't preempt arbitrary code) — it just finishes alone, sending into a buffered channel nobody is reading.

```go
v, err := WithTimeout(100*time.Millisecond, func() int {
    return slowCall()
})
if errors.Is(err, ErrTimeout) { ... }
```

## Why
Most "slow" production code eventually returns — but the caller has already moved on. This pattern protects callers, not callees: the caller's latency budget stays bounded even when the callee doesn't cooperate.

## When to use
- Wrapping a function that doesn't accept `context.Context` (legacy lib, third-party SDK)
- Capping a single call's contribution to a request's latency budget
- Bounding test fixture waits

## When to use context instead (lesson 05)
If `fn` can accept `ctx`, prefer `context.WithTimeout` — the goroutine actually stops. `WithTimeout` here just hides the leak; the goroutine and its resources keep running until `fn` returns on its own.

## Pitfalls
- **The goroutine isn't cancelled.** It runs to completion. For expensive work this leaks CPU + memory until `fn` returns.
- **`out` must be buffered (cap 1).** Otherwise the goroutine blocks on send forever after the timeout — the receiver is gone, and you've leaked a goroutine permanently.
- **`time.After` leaks the timer** until it fires. Fine for one-shot; for hot loops use `time.NewTimer` + `defer t.Stop()`.

## Run it
```bash
go run ./24-timeout/example
```

## Exercise
Implement `WithTimeout[T any](d time.Duration, fn func() T) (T, error)`:
- Return `(fn(), nil)` if `fn` finishes within `d`
- Return `(zero, ErrTimeout)` if `d` elapses first
- Must not block the slow `fn` goroutine from finishing eventually (no permanent goroutine leak even on timeout)

```bash
go test -race ./24-timeout/exercise/...
```

# 05 — Context & Cancellation

## What
`context.Context` carries cancellation signals, deadlines, and request-scoped values across API boundaries and goroutines. A function that may take long should accept a `context.Context` as its first argument.

## Why
Without context, a goroutine has no graceful way to learn it should stop. With context, callers control lifetime: they cancel and the work observes `<-ctx.Done()` and exits cleanly.

## When to use
- Any RPC or I/O call (always pass context)
- Background workers that need a stop signal
- Bounded waits (`context.WithTimeout`, `context.WithDeadline`)
- Cooperative cancellation across goroutine trees

## Pitfalls
- **Always call `cancel()`.** `WithCancel`, `WithTimeout`, `WithDeadline` all return a `cancel` function. Forgetting to call it leaks the context tree. Use `defer cancel()`.
- **Don't store contexts in structs.** Pass them down through function calls.
- **`ctx.Err()` is nil until cancellation.** After cancellation it's `context.Canceled` or `context.DeadlineExceeded`.
- **Don't block on a select without `<-ctx.Done()`** for any long operation — that's how leaks happen.

## Run it
```bash
go run ./05-context-cancellation/example
```

## Exercise
Implement `WaitOrCancel(ctx context.Context, d time.Duration) error`:
- Block for up to `d`, then return `nil`
- If `ctx` is cancelled before `d` elapses, return `ctx.Err()` immediately

```bash
go test ./05-context-cancellation/exercise/...
```

# 21 — Future / Promise

## What
A `Future[T]` represents the result of a computation that's running concurrently. You launch the work and get back a handle; later, you call `Wait()` to retrieve the result, blocking if it's not ready yet.

```go
f := GoFuture(func() *User { return loadUser(42) })
// ... do other work ...
u := f.Wait()
```

## Why
Channels are great for streams; **futures are great for one-shot results**. Three patterns roll into one:

1. Start work eagerly (don't block the caller)
2. Block when (and only when) the result is needed
3. Allow many callers to read the result without re-running the work

## When to use
- Concurrent fetches whose results aren't needed *yet*
- "Compute and forget until later" patterns
- Adapting callback-based APIs to a synchronous-looking style

## Built from
- A goroutine for the work
- An unbuffered channel as a **readiness signal** (closed when the result is set) — Lesson 02
- Memory-model fact: `close(done)` happens-before any subsequent `<-done`, so writes the worker did to `f.val` before the close are visible to readers after — same trick as `sync.Once` (Lesson 15)

## Pitfalls
- **One-shot.** A `Future` resolves once. Need a stream of values? Use a channel directly.
- **Don't reset.** Reusing a `Future` is undefined.
- **Cancellation isn't built in.** Real production futures take a `context` so the worker can bail. We'll keep it minimal.
- **The result is shared.** Multiple `Wait` calls return the same value — fine for immutable data; dangerous for pointers/slices the caller might mutate.

## Run it
```bash
go run ./21-future/example
```

## Exercise
Implement `Future[T]` in [21-future/exercise/exercise.go](21-future/exercise/exercise.go):

```go
type Future[T any] struct { /* unexported */ }
func GoFuture[T any](fn func() T) *Future[T]
func (f *Future[T]) Wait() T
```

- `GoFuture(fn)` starts `fn` in a goroutine and returns immediately
- `Wait()` blocks until `fn` completes, then returns the result
- Multiple `Wait()` calls return the same value

```bash
go test -race ./21-future/exercise/...
```

# 18 — Semaphore (counted via channel)

## What
A semaphore is a counter that limits how many goroutines can be inside a critical section at once. Acquire decrements; Release increments; if the counter is at zero, Acquire blocks.

In Go, the idiomatic implementation uses a **buffered channel of `struct{}`** as a permit pool:

```go
sem := make(chan struct{}, n)   // n permits
sem <- struct{}{}               // Acquire (blocks if full)
<-sem                           // Release
```

The channel's buffered slots *are* the permits. Send to acquire; receive to release. `struct{}` takes zero memory.

## Why
- **Bound concurrency** without spawning a fixed worker pool.
- **Limit parallelism** of arbitrary code blocks (e.g. "no more than 10 in-flight HTTP calls").
- **Resource gating** — DB connections, file descriptors, API quotas.

## When to use vs. worker pool
| | Worker pool (lesson 17) | Semaphore |
|---|---|---|
| Workers | N long-lived goroutines | None — caller's goroutine does the work |
| Submission | `pool.Submit(fn)` | `sem.Acquire(); fn(); sem.Release()` |
| Best for | Recurring tasks, batched work | Ad-hoc concurrency caps inline in business logic |

A semaphore lets you write linear-looking code with a parallelism cap baked in.

## Pitfalls
- **Forgetting `Release`.** Always `defer sem.Release()` after `Acquire`. Same discipline as Mutex.
- **Calling `Release` without holding** — receiving from an empty buffered channel blocks. Don't.
- **Per-call semaphore** doesn't carry across calls. Hold the same `*Semaphore` value everywhere it gates.
- **Blocking forever** if no one releases. Use `TryAcquire` or `context` (next phase) when you need bounded waits.

## Run it
```bash
go run ./18-semaphore/example
```

## Exercise
Implement `Semaphore`:

```go
type Semaphore struct { /* unexported */ }
func NewSemaphore(n int) *Semaphore
func (s *Semaphore) Acquire()           // blocks until a permit is free
func (s *Semaphore) Release()           // gives a permit back
func (s *Semaphore) TryAcquire() bool   // non-blocking; returns true if it got one
```

Hint: a single `chan struct{}` of capacity `n` is everything you need. `TryAcquire` is `select` with a `default`.

```bash
go test ./18-semaphore/exercise/...
go test -race ./18-semaphore/exercise/...
```

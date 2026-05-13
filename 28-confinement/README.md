# 28 — Confinement

## What
**Confinement** means restricting access to a piece of state so that only one goroutine ever touches it. No mutex needed; no atomic; no race possible — because there's no sharing.

```go
c := NewCounter()
defer c.Close()
c.Inc()         // sent over a channel; only the owning goroutine mutates n
fmt.Println(c.Value())
```

Internally, a single owning goroutine runs an event loop and processes `Inc` / `Value` requests off channels. Callers send messages; the goroutine is the only one that reads/writes the integer.

## Why
Don't communicate by sharing memory; share memory by communicating. Confinement is the cleanest way to make a data structure thread-safe **by construction**: there's no critical section because there's no shared access.

It can be slower than a mutex (every operation is at least a channel send + receive). It's also easier to reason about: the structure has the same shape as the actor model, and you can usually copy the design from any single-threaded implementation.

## When to use
- Small state with a simple API and few callers
- State that you want to evolve into a full actor (per-tenant context, per-session machine)
- When you're tired of debugging mutex deadlocks and want the next problem to be visible

## When NOT to use
- Hot paths where channel ops dominate latency — use `sync.Mutex` or `atomic`.
- Read-mostly state with many readers — `sync.RWMutex` (lesson 14) or `atomic.Pointer[T]` is faster.

## Built from
- A goroutine that owns the state (lessons 01, 22)
- A channel per operation (lesson 02)
- A **reply channel** for request/response operations like `Value()` — the caller passes a one-shot return channel into the request

## Pitfalls
- **Reply channel must be sized correctly.** Use `make(chan int, 1)` or an unbuffered chan with a guaranteed reader — never leak it.
- **Close discipline.** `Close` should signal the owning goroutine to exit. After `Close`, further `Inc` / `Value` calls are undefined (don't do it).
- **One goroutine per instance** — many instances = many goroutines. Cheap, but not free. Don't `New` a fresh instance per request.
- **No re-entrance.** Calling `Value()` from inside a callback that itself runs on the owning goroutine deadlocks.

## Run it
```bash
go run ./28-confinement/example
```

## Exercise
Implement a `Counter` whose state is owned by exactly one goroutine. No `sync.Mutex`, no `sync/atomic`.

```go
type Counter struct { /* unexported */ }
func NewCounter() *Counter
func (c *Counter) Inc()
func (c *Counter) Value() int
func (c *Counter) Close()
```

- `NewCounter` starts an owning goroutine.
- `Inc` and `Value` work concurrently.
- `Close` ends the owning goroutine.

```bash
go test -race ./28-confinement/exercise/...
```

Compare it (mentally) against [13-mutex/solution/solution.go](../13-mutex/solution/solution.go) — same contract, different shape.

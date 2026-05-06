# 16 — sync/atomic

## What
The `sync/atomic` package provides **lock-free** primitive operations on integers, pointers, and booleans:

- `atomic.Int64` (and friends: `Int32`, `Uint64`, `Bool`, `Pointer[T]`)
- Methods: `Load`, `Store`, `Add`, `Swap`, `CompareAndSwap`

These are implemented as CPU instructions (LOCK XADD, CMPXCHG, etc.) — no goroutine ever blocks. They're the fastest synchronization primitive.

## Why
A `sync.Mutex` Lock/Unlock pair is ~25–50ns; an atomic add is ~5–10ns. For hot counters and flags, the difference adds up. Plus, no critical section to forget to release.

## When to use
- Counters, sequence numbers, IDs
- Flags ("done", "shutdown", "ready")
- Pointer swaps (`atomic.Pointer[T]` for an immutable-ish snapshot)
- Lock-free check-then-act via `CompareAndSwap`

## When *not* to use
- Anything more complex than a single primitive — atomics don't compose. Want to atomically increment **two** counters? You need a mutex.
- Multi-step state transitions. Mutex protects the *invariant*; atomic just guarantees the read/write happens.

## Pitfalls
- **Plain reads/writes of `int64`** are not atomic. `var n int64; n++` from two goroutines is a race even though it's "just" a single-instruction load-add-store on most CPUs. The compiler is allowed to tear the read.
- **Don't mix atomic and non-atomic access** to the same variable. The race detector flags this.
- **Old-style `atomic.AddInt64(&n, 1)`** still works but is awkward. Prefer the typed wrappers (`atomic.Int64`).
- **`Load`/`Store` provide memory ordering**, but be aware Go's model is "sequentially consistent for atomics" — the same value across goroutines, but interactions with non-atomics still need care.

## Run it
```bash
go run ./16-atomic/example
```

## Exercise
Implement a thread-safe counter using `sync/atomic`:

```go
type AtomicCounter struct { /* unexported */ }
func (c *AtomicCounter) Inc()
func (c *AtomicCounter) Value() int64
```

Same contract as Lesson 13's `Counter`, but use `atomic.Int64` instead of a mutex.

```bash
go test ./16-atomic/exercise/...
go test -race ./16-atomic/exercise/...
```

Compare it (mentally or with a benchmark) against Lesson 13's mutex version — same correctness, less overhead.

# 14 — sync.RWMutex

## What
A `sync.RWMutex` is a mutex with two modes:

- **`Lock()` / `Unlock()`** — exclusive write lock (only one holder, no readers allowed)
- **`RLock()` / `RUnlock()`** — shared read lock (any number of readers, no writers allowed)

It's strictly more expressive than `sync.Mutex` but slightly more expensive (the bookkeeping for "how many readers are inside" isn't free).

## Why
Many real workloads are read-heavy: a config map looked up on every request, a route table, an in-memory cache. `sync.Mutex` would force readers to take turns. `sync.RWMutex` lets them all proceed in parallel — only writers serialize.

## When to use
- Reads vastly outnumber writes (≥ 10:1 is a typical rule of thumb)
- Read critical sections are short
- You can clearly split your operations into "reads" and "writes"

## When *not* to use
- **Light contention** — `sync.Mutex` is simpler and often faster.
- **Writes outnumber reads** — the bookkeeping cost overwhelms the parallel-reads benefit.
- **Very short critical sections** — atomic operations (lesson 16) may beat both.

## Pitfalls
- **Don't upgrade locks.** Holding `RLock` and then trying to `Lock` deadlocks. Release first, then acquire write.
- **Match `RLock` ↔ `RUnlock`, `Lock` ↔ `Unlock`.** Mixing them panics.
- **Same copy bug as `sync.Mutex`.** Don't copy. Embed and pass by pointer.
- **Reads aren't free.** They're cheap, but a tight RLock loop is still slower than reading via atomic.

## Run it
```bash
go run ./14-rwmutex/example
```

## Exercise
Implement a thread-safe `Cache[K, V]`:

```go
type Cache[K comparable, V any] struct { /* unexported */ }
func New[K comparable, V any]() *Cache[K, V]
func (c *Cache[K, V]) Get(key K) (V, bool)
func (c *Cache[K, V]) Set(key K, val V)
```

- `Get` returns `(value, true)` if present, zero value and `false` otherwise.
- `Set` adds or replaces.
- Multiple `Get`s should run in parallel; `Set`s are exclusive.

```bash
go test ./14-rwmutex/exercise/...
go test -race ./14-rwmutex/exercise/...
```

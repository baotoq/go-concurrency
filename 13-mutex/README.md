# 13 — sync.Mutex

## What
A `sync.Mutex` is a mutual-exclusion lock. `Lock()` acquires it (blocking if held); `Unlock()` releases it. Only one goroutine can hold it at a time. Pairs naturally with `defer m.Unlock()` to guarantee release.

## Why
Channels are great for *passing data around*. Mutexes are better for *protecting shared state in place* — a counter, a map, a cache. Trying to use channels for this gets awkward fast.

## When to use
- Shared mutable state with multiple readers and writers
- A small critical section that's faster than channel communication
- Composing existing data structures (a map, a slice) with thread-safety

## Go's rule of thumb
> **Don't communicate by sharing memory; share memory by communicating.**

…but the *sync* package exists for the cases where the inverse is simpler. Use channels for ownership transfer; use mutexes for state in place.

## Pitfalls
- **Forgotten `Unlock`.** Always `defer m.Unlock()` immediately after `m.Lock()`. A panic between Lock and Unlock without `defer` deadlocks every other goroutine forever.
- **Copying a `Mutex` is a bug.** Embed it in a struct; pass the struct by pointer. `go vet` catches most cases.
- **Recursive locking deadlocks.** `sync.Mutex` is *not* re-entrant — locking a held mutex from the same goroutine blocks forever.
- **Holding the lock during I/O** stalls every other goroutine. Keep critical sections small.

## Run it
```bash
go run ./13-mutex/example
```

The example deliberately runs an unsynchronized counter alongside the synchronized one so you can compare with `-race`.

## Exercise
Implement a thread-safe `Counter`:

```go
type Counter struct { /* unexported fields */ }
func (c *Counter) Inc()
func (c *Counter) Value() int
```

- `Inc` increments by 1
- `Value` returns the current value
- Both must be safe for concurrent use

```bash
go test ./13-mutex/exercise/...
go test -race ./13-mutex/exercise/...
```

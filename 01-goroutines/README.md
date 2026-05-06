# 01 — Goroutines

## What
A goroutine is a lightweight thread managed by the Go runtime. The `go` keyword in front of a function call launches it concurrently. The runtime multiplexes many goroutines onto a small pool of OS threads.

## Why
Goroutines let you run independent work simultaneously: I/O concurrency (many requests in parallel), CPU parallelism (multi-core work), or just structuring async logic.

## When to use
- Anything that doesn't need to be serialized
- Background work the caller doesn't need to wait for inline
- Fan-out: dispatching many independent tasks

## Pitfalls
- **Goroutine leaks** — a goroutine that never exits because nothing closes its channel or signals done.
- **Loop variable capture** — pre-Go 1.22, `for i := range xs { go func(){ use(i) }() }` captured the same `i` across iterations. Go 1.22+ fixes this; still pass loop vars as args when in doubt.
- **Forgetting to wait** — `main` returning kills all goroutines. Use `sync.WaitGroup` or coordinate via channels.
- **Race conditions** — concurrent access to shared state without synchronization. Always run tests with `-race`.

## Run it
```bash
go run ./01-goroutines/example
```

## Exercise
Implement `Run(n int, work func(i int))` in `exercise/exercise.go`. It must:
- Call `work(i)` for `i = 0..n-1` concurrently (each in its own goroutine)
- Block until every call has finished

```bash
go test ./01-goroutines/exercise/...
go test -race ./01-goroutines/exercise/...
```

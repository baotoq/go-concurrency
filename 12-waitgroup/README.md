# 12 — sync.WaitGroup

## What
A `sync.WaitGroup` is a counter for goroutines. `Add(delta)` increments, `Done()` decrements (alias for `Add(-1)`), `Wait()` blocks until the counter reaches zero. Go 1.25+ adds `Go(func())` which combines `Add(1)` + spawn + `defer Done()` in one call.

## Why
You need a way to know "all my goroutines finished." Channels can do it (close-then-range), but a WaitGroup is simpler when you don't care about returned values — only about completion.

## When to use
- Fire and forget a fixed set of tasks, wait for all
- Coordinate the close of a downstream channel after N producers finish
- Coordinate test goroutine cleanup

## Pitfalls
- **Add inside the goroutine** is a race. Always `wg.Add(1)` *before* `go func() { ... }()`. Or use `wg.Go` which does both atomically.
- **Forgetting `defer wg.Done()`** causes `Wait` to hang forever if the goroutine panics or returns early.
- **Reusing a WaitGroup before `Wait` returns** is undefined. Wait must run before the next batch of Adds.
- **Negative counter panics.** Don't call `Done` more times than `Add`.

## Run it
```bash
go run ./12-waitgroup/example
```

## Exercise
Implement `ParallelMap[T, U any](items []T, fn func(T) U) []U`:
- Apply `fn` to each input concurrently (one goroutine per item)
- Return results in the **same order** as the inputs (order matters!)
- Wait until every goroutine finishes before returning

The trick: each goroutine writes to its **own index** of the result slice. No mutex needed — each goroutine "owns" one slot.

```bash
go test ./12-waitgroup/exercise/...
go test -race ./12-waitgroup/exercise/...
```

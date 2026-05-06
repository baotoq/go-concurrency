# 09 — Fan-In (Merge)

## What
Fan-in (a.k.a. **merge**) collapses many input channels into one output channel. Every value from every input shows up on the output, in some interleaved order.

## Why
The natural counterpart to fan-out. Once you've split work across N workers, you usually need a single stream of results to feed the next stage.

## When to use
- Combine results from a fan-out worker pool
- Merge multiple event sources of the same type
- Build "first-of-many" / select-style patterns over an arbitrary number of channels

## Pitfalls
- **Close discipline.** Output must close only after **every** input is closed and drained. `sync.WaitGroup` solves this cleanly: one Add per input, one Done when its goroutine exits, a separate goroutine closes after `Wait`.
- **Order is non-deterministic.** Inputs interleave however the scheduler picks; never assume a stable order across inputs.
- **Static input list.** `Merge(ins ...)` fixes the inputs at call time. If new channels arrive *during* the merge, you need lesson 11 (bridge).

## Run it
```bash
go run ./09-fan-in/example
```

## Exercise
Implement `Merge[T any](ins ...<-chan T) <-chan T`:
- Forward every value from every `ins[i]` to a single output channel
- Close the output once every input is closed and drained
- `Merge()` with no inputs returns an already-closed channel

```bash
go test ./09-fan-in/exercise/...
```

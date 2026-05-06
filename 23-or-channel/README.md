# 23 — Or-Channel

## What
Combine N "done" channels into a single channel that **closes when any of them closes**. The "first to fire wins" composition.

```go
done := Or(timeout, ctxDone, abortSignal)
<-done   // unblocks the moment ANY of the inputs closes
```

The classic implementation is a beautifully recursive 12-liner from Katherine Cox-Buday's *Concurrency in Go*.

## Why
`select` already handles "wait for one of N channels". Why a function?

- `select` cases are fixed at compile time. If you have a `[]<-chan struct{}` of unknown length, you can't put them all in cases.
- Composability: pass the resulting channel to anything that takes a `<-chan struct{}`.
- Reuse: build "or done" once, use it as a primitive.

## When to use
- Combine multiple done/cancel signals into one
- "First of many" semantics over a slice of channels
- Build a one-line "did anything happen?" check

## Built from
- Goroutines + `select` (Lessons 01, 04)
- Channel close as broadcast (Lesson 02)
- **Recursion** (the only surprising piece)

## The recursive trick

Why recursion? Because `select` only takes a fixed set of cases. To handle a variable-length slice, you peel off the first 3 channels (or 2 for the base case) and recurse on the rest:

```go
select {
case <-channels[0]:
case <-channels[1]:
case <-channels[2]:
case <-Or(append(channels[3:], orDone)...):  // recurse on the tail
}
```

Why include `orDone` in the recursive call? It lets the parent's exit terminate the child goroutine — once the outer `Or` closes its `orDone`, the recursive sibling's `select` unblocks too, propagating the close.

## Pitfalls
- **No values.** This is for *signaling*, not data. Inputs and outputs carry `struct{}`.
- **Goroutines per call.** Each call to `Or` spawns goroutines proportional to N (because of recursion). For very large N, this gets pricey — but it's still O(N) goroutines, which Go handles fine into the thousands.
- **Don't expect a value back.** `<-Or(...)` always reads `struct{}{}` (or zero value); only the *closing* matters.

## Run it
```bash
go run ./23-or-channel/example
```

## Exercise
Implement `Or` in [23-or-channel/exercise/exercise.go](23-or-channel/exercise/exercise.go):

```go
func Or(channels ...<-chan struct{}) <-chan struct{}
```

- 0 inputs → return nil (a nil channel blocks forever, which is the right semantics)
- 1 input → return it directly
- 2+ inputs → return a new channel that closes when any input closes

```bash
go test -race ./23-or-channel/exercise/...
```

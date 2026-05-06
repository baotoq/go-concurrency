# 10 — Tee

## What
Tee takes one input channel and returns **two** output channels. Every value from the input is delivered to **both** outputs before moving on to the next value.

## Why
Sometimes two consumers need to see the same stream — for example, one logs while the other processes — without one side draining the channel away from the other.

## When to use
- Mirror a stream to a logger or metrics sink without consuming it
- Run two pipelines on the same data
- Build a "broadcast to a fixed set" primitive (generalize to N with a multi-tee)

## Pitfalls
- **A slow consumer stalls the other.** Tee blocks on each send, so the slowest consumer paces both. To decouple, add buffering or a drop policy.
- **Both outputs must close** when the input closes. Easy to miss the second `defer close`.
- **Mutable shared values are dangerous.** If you send a pointer or slice, both consumers receive the same reference — mutation by one is observed by the other. Send copies or treat values as immutable.

## Run it
```bash
go run ./10-tee/example
```

## Exercise
Implement `Tee[T any](in <-chan T) (<-chan T, <-chan T)`:
- Every value from `in` must be sent to **both** returned channels
- Both channels close when `in` closes

Hint: send to whichever output is ready first (using `select`), then send to the other on the next iteration of an inner loop. Setting a local variable to `nil` after sending disables that case for the rest of the iteration.

```bash
go test ./10-tee/exercise/...
```

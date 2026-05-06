# 07 — Pipeline

## What
A pipeline is a chain of stages where each stage has the shape `func(in <-chan In) <-chan Out`. The output of one stage feeds the next, and every stage runs in its own goroutine. Data flows; back-pressure flows the other way for free.

## Why
Pipelines compose. Each stage owns one job. Channels carry both data and synchronization, so you don't need locks to coordinate between stages.

## When to use
- Streaming transformations: parse → validate → enrich → store
- CPU-bound work that can overlap with I/O
- When the data shape is "stream of values", not "request/response"

## Pitfalls
- **Each stage must close its output** when its input drains. Forget once → leak forever.
- **Errors need a strategy.** A bare `<-chan T` has nowhere for errors to go. Either pair it with an error channel, return `Result[T]` values, or carry a `context` for cancellation on first error.
- **A stuck downstream stage** blocks every upstream stage. That's intentional (back-pressure), but spot it when debugging stalls.

## Run it
```bash
go run ./07-pipeline/example
```

## Exercise
Implement `Square(in <-chan int) <-chan int`:
- Read each int from `in`, square it, send to the returned channel
- Close output when `in` closes

The tests also verify that two `Square` stages compose: feeding `Square`'s output into another `Square` raises each value to the 4th power.

```bash
go test ./07-pipeline/exercise/...
```

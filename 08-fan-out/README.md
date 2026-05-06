# 08 — Fan-Out

## What
Fan-out distributes work from a single input channel across **N worker goroutines**. The Go runtime guarantees that each value is delivered to exactly one worker — so the workload is sharded for free.

## Why
Parallelize CPU-bound work or hide latency in I/O-bound work. Worker count gives you a fixed cap on concurrency, which is usually what you want.

## When to use
- Independent tasks that can run in parallel (no shared state, no order dependency)
- I/O-bound work where workers spend time waiting (HTTP, DB, disk)
- When you need a hard cap on in-flight work

## Pitfalls
- **Order is lost.** Output arrives in the order workers finish, not the input order. If order matters, tag each input with a sequence number and reorder downstream.
- **Output close timing.** The output channel must close after **every** worker has exited — not when any one does. `sync.WaitGroup` is the standard tool.
- **Slow consumer = idle workers.** A slow downstream backs everything up. That's correct back-pressure, but it can look like a hang.

## Run it
```bash
go run ./08-fan-out/example
```

## Exercise
Implement `FanOut(in <-chan int, n int, work func(int) int) <-chan int`:
- Launch `n` worker goroutines that all read from `in`
- Each worker calls `work(v)` and sends the result to the output channel
- Close output once all workers exit (i.e. once `in` is closed and drained)

```bash
go test ./08-fan-out/exercise/...
```

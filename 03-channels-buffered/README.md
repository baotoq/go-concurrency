# 03 — Buffered Channels

## What
A buffered channel (`make(chan T, n)`) holds up to `n` values without a receiver. Sends block only when the buffer is full; receives block only when it's empty.

## Why
Buffering decouples producer and consumer rates. The producer can move on while up to `n` items wait in the queue.

## When to use
- Smooth out bursts (producer is bursty, consumer is steady)
- Bound concurrency (capacity = max in-flight)
- Implement a semaphore (`make(chan struct{}, n)` — see lesson 18)

## Pitfalls
- **Buffering hides bugs.** A leaky goroutine on the consumer side may go undetected because the producer never blocks.
- **Cap is not a recommendation.** Capacity affects throughput, latency, and memory. Pick a real number, not "100 just because".
- **`len(ch)` and `cap(ch)`** report current size and total capacity but are racy — only useful for diagnostics.

## Run it
```bash
go run ./03-channels-buffered/example
```

## Exercise
Implement `Batch[T any](in <-chan T, size int) <-chan []T`:
- Collect items from `in` into batches of length `size`
- Emit each full batch on the output channel
- When `in` closes, emit any partial final batch (if non-empty), then close output

```bash
go test ./03-channels-buffered/exercise/...
```

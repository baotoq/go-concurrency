# 17 — Worker Pool

## What
A worker pool is a fixed set of long-lived goroutines that pull jobs from a queue. Different from `FanOut` (lesson 08): a pool is **long-lived** — you submit work over time, not all at once.

## Why
Bound concurrency for *recurring* work. Server with 1000 incoming requests/sec but only 16 cores? Spin up 32 workers and let them drain a job queue. Backpressure is automatic (the queue fills up).

## When to use
- Long-lived servers, daemons, batch processors
- Anywhere you want a hard cap on parallel work *and* the work arrives over time
- When the cost of spawning a goroutine per task is not free (rare in Go, but it adds up at high frequency)

## Pitfalls
- **Submit after Stop is a footgun.** Decide in advance: panic, drop, or block? In this exercise, `Submit` after `Stop` is undefined (don't do it).
- **Graceful shutdown matters.** `Stop` should let in-flight jobs finish, not abandon them. The queue should be drained, not just closed mid-iteration.
- **Bounded queue** vs **unbounded queue** — both are valid. Bounded gives backpressure (`Submit` blocks); unbounded grows memory if producers outpace consumers. Pick deliberately.
- **One worker pool per concern.** A single pool shared between fast jobs and slow jobs lets the slow ones starve the fast ones.

## Run it
```bash
go run ./17-worker-pool/example
```

## Exercise
Implement a `Pool` with this API:

```go
type Pool struct { /* unexported */ }
func NewPool(n int) *Pool
func (p *Pool) Submit(job func())
func (p *Pool) Stop()
```

- `NewPool(n)` starts `n` worker goroutines that read from an internal channel.
- `Submit(job)` enqueues the job (it will run on some worker).
- `Stop()` waits for every previously-submitted job to finish, then exits all workers.

Hint: an internal `chan func()`. `Submit` sends; workers `range` over it. `Stop` closes the channel and `Wait`s on a `sync.WaitGroup`.

```bash
go test ./17-worker-pool/exercise/...
go test -race ./17-worker-pool/exercise/...
```

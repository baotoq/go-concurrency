# 02 — Unbuffered Channels

## What
A channel is a typed pipe. Goroutines send values into it; others receive. An unbuffered channel (`make(chan T)`) has zero capacity: every send blocks until a receiver takes the value, and every receive blocks until a sender provides one.

## Why
Unbuffered channels are a synchronization tool, not a queue. Send/receive forms a rendezvous: the sender knows the receiver got the value at the moment the send returns.

## When to use
- Hand off ownership between goroutines
- Coordinate "ready" / "done" signals
- Force lockstep between producer and consumer (backpressure for free)

## Pitfalls
- **Send on closed channel = panic.** Only the sender should close.
- **Receive from a closed channel returns zero value + ok=false.** Use `v, ok := <-ch`.
- **Range over channel iterates until closed.** If you never close, `range` blocks forever → leak.
- **Nil channel blocks forever** on both send and receive. Useful with `select`, dangerous otherwise.

## Run it
```bash
go run ./02-channels-unbuffered/example
```

## Exercise
Implement `Echo(in <-chan string) <-chan string` in `exercise/exercise.go`:
- Read each string from `in`, uppercase it, send it to the returned channel
- When `in` closes, close the output channel and exit

```bash
go test ./02-channels-unbuffered/exercise/...
```

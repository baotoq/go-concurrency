# 27 — Actor Monitor (Supervise)

## What
A **supervisor** that runs a worker and restarts it whenever it exits, until the supervisor's own context is cancelled. This is Erlang's "let it crash + supervise" idea, ported to Go.

```go
n := Supervise(ctx, func(ctx context.Context) {
    runRiskyWorker(ctx)   // may panic, may return early
})
fmt.Println("worker invocations:", n)
```

When `runRiskyWorker` returns (cleanly or via recovered panic), the supervisor calls it again — with a fresh context derived from the outer one. When the outer context is cancelled, the supervisor stops calling the worker and returns the restart count.

## Why
Workers fail. Network blips, transient errors, panics from a single bad input. You don't want one bad event to take down your event loop. The supervisor pattern decouples **failure** from **fatal**: failures restart the worker; only `ctx` cancellation actually shuts things down.

## When to use
- A long-lived background worker that *should* never exit
- A consumer loop that can recover by reconnecting (Kafka, websocket, DB pool)
- Anywhere "if it dies, just start a fresh one" is the right policy

## When NOT to use
- A failing job means the input is poison and you must escalate — restart will just re-poison.
- The worker has expensive setup; restarting it constantly is worse than fixing the bug.

## Built from
- `context.Context` cancellation (lesson 05)
- `defer recover()` to convert panics into restarts (or let them through, your call)
- A simple `for { if ctx.Err() != nil; work(ctx) }` loop

## Pitfalls
- **Restart storm.** A worker that exits in 1µs and gets restarted in a tight loop will pin a CPU. Real production code adds backoff between restarts.
- **Shared state.** If the worker mutates state across restarts (e.g. open file handles, half-written buffers), restarting won't help — fix the worker.
- **Lost work.** Anything in-flight when the worker exits is gone. Use durable queues if the work matters.
- **Panic policy.** Convert panics into restarts (`recover` inside the wrapper) or let them propagate (kill the whole program). Make a deliberate choice.

## Run it
```bash
go run ./27-actor-monitor/example
```

## Exercise
Implement `Supervise` in [27-actor-monitor/exercise/exercise.go](27-actor-monitor/exercise/exercise.go):

```go
func Supervise(ctx context.Context, work func(ctx context.Context)) int
```

- Call `work(ctx)`. When it returns, if `ctx.Err() == nil`, call it again.
- Return when `ctx` is done. The return value is the total number of `work` invocations.

```bash
go test -race ./27-actor-monitor/exercise/...
```

# 22 — Heartbeat

## What
A long-running goroutine that emits a periodic "I'm still alive" signal on a channel. Callers (or test harnesses) can watch the heartbeat to detect a stuck or hung worker.

```go
hb := Heartbeat(ctx, 100*time.Millisecond)
for range hb {
    // got a pulse — the worker is alive
}
// ctx cancelled → hb is closed → range exits
```

## Why
- **Liveness detection.** A worker that loops doing real work might also be looping on a deadlock. A heartbeat lets you tell the difference.
- **Test instrumentation.** A test can verify "this worker is making progress" without inspecting its internals.
- **Watchdogs.** External monitoring decides "kill if no heartbeat for 5s."

## When to use
- Anything long-running you don't fully trust to make progress
- Tests for goroutines that have side effects but no return value
- Distributed systems analogs (kubelet probes, gossip pings, etc. — same idea, different scale)

## Built from
- `time.NewTicker` for the periodic timer (Lessons 04, 05)
- `select` over `ctx.Done()` and the ticker's C channel (Lessons 04, 05)
- Channel close as broadcast (Lesson 02)

## The non-blocking-emit trick

A subtle question: what should the goroutine do if **no one is reading** the heartbeat? Two reasonable answers:

1. **Block until someone reads** — heartbeats become a hard requirement (your worker grinds to a halt if the watcher dies).
2. **Drop pulses** — if no one's listening *right now*, just skip this beat. Watcher reads what's there when it comes back.

Option 2 is the production answer. The pattern:

```go
select {
case heartbeat <- struct{}{}:    // emit if someone's ready
default:                         // else drop, don't block
}
```

That's `select`-with-`default` again — same trick as `TryAcquire` in Lesson 18.

## Pitfalls
- **Forgetting `Stop()` on the ticker.** `time.NewTicker` allocates a goroutine; `defer ticker.Stop()` releases it. `time.Tick(d)` is the leaky alternative — it has no `Stop`. Avoid it in production code.
- **Heartbeats and work on the same channel.** Don't merge them; consumers can't distinguish "I'm alive" from "here's a result."
- **Choosing the period.** Too fast = noise. Too slow = bad detection. Match it to your work-unit size.

## Run it
```bash
go run ./22-heartbeat/example
```

## Exercise
Implement `Heartbeat(ctx, period)` in [22-heartbeat/exercise/exercise.go](22-heartbeat/exercise/exercise.go):

```go
func Heartbeat(ctx context.Context, period time.Duration) <-chan struct{}
```

- Returns a channel that emits a pulse every `period`
- Closes the channel when `ctx` is cancelled
- Drops pulses if no one is listening (don't block the heartbeater)

```bash
go test -race ./22-heartbeat/exercise/...
```

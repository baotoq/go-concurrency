# 11 — Bridge

## What
Bridge flattens a **channel-of-channels** into a single channel. The input is `<-chan <-chan T` — a stream where each element is itself a channel of values. The output is a single `<-chan T` carrying every value from every inner channel in the order they arrive.

## Why
When the *number* of upstream sources isn't known up front (lesson 09 fixed it at call time), bridge keeps merging as new channels arrive over time. It turns a dynamic graph back into a stream.

## When to use
- A producer dynamically spawns new sub-streams (one per request, per session, per partition)
- Replay a sequence of finite channels as one continuous stream
- Build "queue of queues" abstractions

## Pitfalls
- **Order across inner channels is preserved**, but values from different inner channels are processed serially in this simple form. To interleave them, combine bridge with merge (lesson 09).
- **Closing.** Output closes only when the **outer** channel is closed AND the **last inner** channel has been drained.
- **Nil inner channel.** `<-nil` blocks forever. Either skip nil values explicitly or trust the producer not to send them.

## Run it
```bash
go run ./11-bridge/example
```

## Exercise
Implement `Bridge[T any](chans <-chan <-chan T) <-chan T`:
- Receive each inner channel from `chans`, drain it fully (all values forwarded to output), then move to the next
- Close the output when `chans` is closed and the last inner channel is drained

```bash
go test ./11-bridge/exercise/...
```

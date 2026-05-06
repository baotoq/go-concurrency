# 06 — Generator

## What
A generator is a function that returns a `<-chan T` and feeds values into it from a finite source (slice, range, file, DB cursor). It's the source end of a pipeline.

## Why
Generators turn a collection — or an infinite series — into a channel. Once your data is on a channel, every other concurrency pattern in this curriculum applies to it.

## When to use
- Adapt a slice / iterator / cursor to the channel world
- Decouple production rate from consumption (with buffering)
- Provide the input stage of a pipeline

## Pitfalls
- **Forgetting to close** — consumers using `range` block forever, your goroutine leaks.
- **Blocking on send forever** — if the consumer abandons the channel mid-stream, your generator goroutine never exits. Pass a `context.Context` to bail out cleanly.
- **Eager vs lazy** — sending all values up-front needs a buffered channel of the same size. Streaming one-at-a-time is the usual choice.

## Run it
```bash
go run ./06-generator/example
```

## Exercise
Implement `From[T any](items ...T) <-chan T`:
- Yield each item in order on the returned channel
- Close the channel when done

```bash
go test ./06-generator/exercise/...
```

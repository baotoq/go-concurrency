# 04 — Select

## What
`select` waits on multiple channel operations at once. Whichever case is ready first runs; if several are ready, one is chosen at random. A `default` case makes the select non-blocking.

## Why
Select is how you compose channel operations: timeouts, cancellation, multiplexing inputs, prioritizing — none of these work with a plain receive.

## When to use
- Multiplex inputs from several channels
- Implement timeouts (`<-time.After(d)`)
- Implement cancellation (`<-ctx.Done()`)
- Non-blocking try-send / try-receive (with `default`)

## Pitfalls
- **Empty select blocks forever** — `select {}` is sometimes used to park a goroutine intentionally; otherwise it's a bug.
- **`time.After` leaks** in a hot loop — it allocates a timer every iteration. Use `time.NewTimer` + `Reset`.
- **Random case selection** — don't rely on a particular case winning when both are ready. For priority, use nested selects.
- **Nil channel disables a case** — set a channel to `nil` inside a select to disable that case dynamically.

## Run it
```bash
go run ./04-select/example
```

## Exercise
Implement `Race(a, b <-chan int) int`:
- Return whichever channel produces a value first
- Don't drain the loser

```bash
go test ./04-select/exercise/...
```

# 19 — errgroup

## What
A `sync.WaitGroup` that **collects errors** and **cancels its context on first failure**. Production Go code uses `golang.org/x/sync/errgroup` for this; we'll build a stdlib-only equivalent to learn the pattern.

```go
g, ctx := WithContext(context.Background())
g.Go(func() error { return work1(ctx) })
g.Go(func() error { return work2(ctx) })
if err := g.Wait(); err != nil { ... }
```

## Why
With plain `WaitGroup`, every goroutine has to manually plumb errors back through some channel/slice/sync.Once. Doing this right is fiddly and easy to get wrong (especially "stop the others when one fails"). `errgroup` codifies the pattern.

## When to use
- Run N independent operations in parallel; if any fails, stop the rest
- Replace any "waitgroup + error channel + cancel" boilerplate
- Bound concurrent work across goroutine trees with one shared context

## Built from
- `sync.WaitGroup` — wait for all goroutines (Lesson 12)
- `sync.Once` — capture only the *first* error (Lesson 15)
- `context.WithCancel` — cancel siblings on first error (Lesson 05)

## Pitfalls
- **`g.Wait()` returns the first error**, not all of them. If you need to collect all, that's a different pattern.
- **`Go` blocks the launching goroutine briefly** during `Add(1)` — call it from the parent, not from inside another goroutine that could race.
- **`Wait` returns even if no `Go` was called.** Empty group → nil error, immediate return.
- **The cancel function** must always be called (Wait does it). Don't `defer cancel` separately or you'll cancel before Wait returns.

## Run it
```bash
go run ./19-errgroup/example
```

## Exercise
Implement `Group` in [19-errgroup/exercise/exercise.go](19-errgroup/exercise/exercise.go):

```go
type Group struct { /* unexported */ }
func WithContext(ctx context.Context) (*Group, context.Context)
func (g *Group) Go(fn func() error)
func (g *Group) Wait() error
```

Behavior:
- `Go(fn)` runs `fn()` in a goroutine
- The first non-nil error from any `fn` is captured
- When that first error happens, **the returned `ctx` is cancelled** so other in-flight goroutines can bail
- `Wait` blocks until every `Go` completes, then returns the first captured error (or nil)

```bash
go test -race ./19-errgroup/exercise/...
```

# 15 — sync.Once

## What
`sync.Once` runs a function **exactly once**, no matter how many goroutines call it concurrently. After it runs, all subsequent calls return immediately.

```go
var once sync.Once
once.Do(func() { /* runs exactly once */ })
```

Go 1.21 added type-aware variants:

- `sync.OnceFunc(fn)` — wraps a `func()`, returns a `func()` that runs `fn` once
- `sync.OnceValue(fn)` — for a `func() T`, returns a memoized `func() T`
- `sync.OnceValues(fn)` — for a `func() (T1, T2)`

## Why
Lazy initialization. You want the first caller to do the setup; everyone else waits for them and gets the result.

## When to use
- Singleton initialization (open a DB pool, parse a regex, load a config)
- Expensive computation cached across all callers
- One-shot setup inside a struct method, without making the constructor mandatory

## Pitfalls
- **Once is one-time.** You can't reset it. Need that? Use a different primitive.
- **Don't copy `sync.Once`.** Same rule as Mutex — pass by pointer.
- **The function inside `Do` is mostly fire-and-forget.** Returning errors from it is awkward. `OnceValues` is the modern answer for that.
- **Calls to `Do` are blocking.** While the first caller's function runs, all other callers wait. If the function panics, `Do` will refuse to retry — the once is "consumed."

## Run it
```bash
go run ./15-once/example
```

## Exercise
Implement a generic `Lazy[T]`:

```go
type Lazy[T any] struct { /* unexported */ }
func NewLazy[T any](init func() T) *Lazy[T]
func (l *Lazy[T]) Get() T
```

- The first call to `Get` runs `init` and caches the result.
- All subsequent calls return the cached result, regardless of concurrency.
- Under a race of N concurrent `Get` calls, `init` is invoked **exactly once**.

```bash
go test ./15-once/exercise/...
go test -race ./15-once/exercise/...
```

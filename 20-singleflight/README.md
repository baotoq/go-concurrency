# 20 — singleflight

## What
**Deduplicate concurrent identical work.** While one goroutine is computing `fn()` for a key, other callers asking for the same key wait and get the same result instead of running `fn` again. Production Go code uses `golang.org/x/sync/singleflight`; we'll build a stdlib-only equivalent.

```go
var g singleflight.Group[string, *User]
user, err := g.Do("user:42", func() (*User, error) {
    return loadFromDB(42)
})
```

If 100 goroutines all hit `g.Do("user:42", ...)` at the same time, `loadFromDB(42)` runs **once**. All 100 wait for it. All 100 get the same `*User` and `error`.

## Why
**Cache stampede protection.** A cold cache + 1000 concurrent requests for the same key = 1000 DB hits in your "we have a cache" world. singleflight collapses them to one.

## When to use
- Cache miss handling (deduplicate the upstream call)
- Expensive idempotent computations (parsing the same config N times concurrently)
- Coalescing identical RPC calls
- Memoizing per-key, where the key isn't known up front (vs `sync.Once` which is global)

## Pitfalls
- **Identical doesn't mean idempotent.** If `fn` has side effects, sharing the result is wrong — pick something else.
- **Errors are shared too.** All concurrent callers see the same error. If one caller wanted retry-on-failure semantics, this isn't for them.
- **Context propagation is awkward.** The first caller's context "wins" — if it cancels, all waiters see the cancellation. The real `singleflight` package has `DoChan` / `Forget` to deal with this; we'll skip those.
- **Deletion timing matters.** Delete the entry **after** `fn` finishes but **before** `Done` is signaled, or new callers might re-piggyback on a stale result.

## Built from
- `sync.Mutex` — protect the in-flight map (Lesson 13)
- `sync.WaitGroup` — block waiters until result is ready (Lesson 12)

## Run it
```bash
go run ./20-singleflight/example
```

## Exercise
Implement `Group[K, V]` in [20-singleflight/exercise/exercise.go](20-singleflight/exercise/exercise.go):

```go
type Group[K comparable, V any] struct { /* unexported */ }
func (g *Group[K, V]) Do(key K, fn func() (V, error)) (V, error)
```

- First call with `key`: run `fn`, store result, return it
- Concurrent calls with same `key`: wait for the first, return its `(value, error)`
- Different keys: independent

```bash
go test -race ./20-singleflight/exercise/...
```

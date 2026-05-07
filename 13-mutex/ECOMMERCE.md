# 13 — sync.Mutex · E-Commerce

## Scenario: In-memory rate limiter for the coupon-validation API

You expose a `POST /coupon/validate` endpoint. Marketing keeps generating coupon codes, and bots keep brute-forcing them. You want a per-IP rate limit (30 req/min) enforced in-process *before* any DB hit, with no Redis dependency for the hot path.

A `map[string]*ipBucket` is shared across all HTTP handler goroutines. You must protect it.

## Pattern fit

Mutex is the right primitive for **shared mutable state in place** — exactly when channels would be awkward.

```go
type Limiter struct {
    mu      sync.Mutex
    buckets map[string]*bucket
}

func (l *Limiter) Allow(ip string) bool {
    l.mu.Lock()
    defer l.mu.Unlock()

    b, ok := l.buckets[ip]
    if !ok {
        b = &bucket{tokens: 30, refilledAt: time.Now()}
        l.buckets[ip] = b
    }
    return b.tryConsume()
}
```

Channels here would be silly — there's no value to "hand off." You're updating a counter inside a struct. Mutex is two lines and obvious.

## Other commerce in-memory state behind a mutex

- **Cart hold/reservation registry** during checkout (SKU → reservation expiry)
- **Connection pool counters** (in-flight queries, eviction LRU)
- **Order-number sequence generator** (small `mu` around an `int`, though `atomic.Int64` is better — lesson 16)
- **Feature-flag cache** mutated on config push

## Why not RWMutex (lesson 14) or atomic (lesson 16)?

- **RWMutex** wins when reads vastly outnumber writes. The limiter writes on *every* call (decrement). 50/50 read/write → plain Mutex is faster.
- **Atomic** wins for a single primitive (one counter). The bucket here has multiple fields (tokens + timestamp) that must update together — atomics don't compose, you'd need a lock anyway.

## Pitfalls in this scenario

- **Holding the lock during I/O**: do not call `db.Query` while holding `l.mu`. Every other request to the limiter would queue behind a network round-trip. Keep critical sections short.
- **Forgotten `Unlock`**: always `defer mu.Unlock()` immediately after `mu.Lock()`. A panic between the two without `defer` deadlocks every request to your service.
- **Copying the struct**: `Limiter` must always be passed by pointer. `go vet` catches the obvious cases.
- **Map growth**: the `buckets` map grows with unique IPs forever. Add a janitor goroutine that periodically locks, sweeps stale buckets, unlocks.
- **Recursive locking**: `sync.Mutex` is not re-entrant. If `Allow` calls a helper that also locks `mu`, you deadlock.

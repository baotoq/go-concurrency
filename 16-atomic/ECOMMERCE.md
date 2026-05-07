# 16 — sync/atomic · E-Commerce

## Scenario: Per-handler request counters and a shutdown flag

Every HTTP handler increments a counter so `/metrics` can report request rates. Every handler also checks a "draining" flag so a SIGTERM can ask the server to refuse new traffic while in-flight requests finish.

Both are **single primitives** updated thousands of times per second. Wrapping a `sync.Mutex` around an `int64` for this is overkill — and measurably slower.

## Pattern fit

```go
type ServerStats struct {
    requests atomic.Int64
    draining atomic.Bool
}

func (s *ServerStats) Handle(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if s.draining.Load() {
            http.Error(w, "shutting down", http.StatusServiceUnavailable)
            return
        }
        s.requests.Add(1)
        next.ServeHTTP(w, r)
    })
}

func (s *ServerStats) BeginDrain() { s.draining.Store(true) }
func (s *ServerStats) Count() int64 { return s.requests.Load() }
```

A mutex Lock/Unlock pair is ~25–50ns per request; an atomic add is ~5–10ns. On a 50k req/s service that's measurable wall-clock CPU, plus zero risk of forgetting an Unlock.

## Other commerce atomics

- **Order number generator**: `atomic.Int64.Add(1)` for monotonic IDs (when you don't need DB-assigned IDs).
- **Idempotency-key first-write wins**: `atomic.Pointer[Result].CompareAndSwap` to publish the first computed result and let later duplicates load it.
- **Currently-in-flight payments** counter — for the shutdown gate to wait until it hits zero.
- **Hot config snapshot pointer**: `atomic.Pointer[Config]` swapped wholesale when ops pushes new pricing rules; readers `Load()` lock-free.
- **Cache hit/miss counters** in your product cache.

## When *not* to use atomic

- **More than one related field**: "decrement inventory AND mark as reserved" needs a mutex (or a CAS-loop on a struct, or — usually better — a DB transaction).
- **Multi-step state transitions**: a state machine for an order (`pending → paid → shipped`) wants explicit locking with invariants.

Atomic guarantees the read/write happens; mutex protects the *invariant*.

## Pitfalls in this scenario

- **Plain `int64` reads/writes are NOT atomic** even on 64-bit CPUs — the compiler can tear them. `var n int64; n++` from two goroutines is a race even though it looks like one CPU instruction.
- **Mixing atomic and non-atomic access** to the same field is a race. The race detector flags this; trust it.
- **Old API (`atomic.AddInt64(&n, 1)`) still works but is awkward**: prefer `atomic.Int64` typed wrappers (Go 1.19+).
- **`atomic.Pointer[Config]`** with a config struct works only if the struct is treated as immutable post-publish. Mutating after Store racing with a Load is a race.

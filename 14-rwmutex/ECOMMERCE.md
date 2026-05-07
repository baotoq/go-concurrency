# 14 — sync.RWMutex · E-Commerce

## Scenario: In-process feature-flag cache

Every request handler asks "is `checkout_v2` enabled for this user segment?" — that's tens of thousands of reads per second. Flag values change rarely (a few times an hour, when ops flips a flag in the admin UI or a config push lands).

Reads vastly outnumber writes. Forcing all readers to take turns through a `sync.Mutex` would serialize the hottest path in your app.

## Pattern fit

`sync.RWMutex` lets every reader through in parallel. Writers (the rare config-update goroutine) get exclusive access only when they actually flip a flag.

```go
type FlagCache struct {
    mu    sync.RWMutex
    flags map[string]bool
}

func (c *FlagCache) IsOn(name string) bool {
    c.mu.RLock()
    defer c.mu.RUnlock()
    return c.flags[name]
}

func (c *FlagCache) Set(name string, on bool) {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.flags[name] = on
}
```

Read traffic gets near-parallel throughput; the rare write briefly serializes everyone, then back to parallel reads.

## Other commerce read-heavy structures

- **Catalog price/availability cache** — millions of reads/min, updates from a Kafka topic every few seconds.
- **Tax-rate table** by ZIP — read on every cart compute, refreshed nightly.
- **Routing table** for region-aware handlers — read per request, edited rarely.
- **Currency conversion rates** — read on every product card, refreshed every 5 min.

## When to switch primitive

| Workload | Use |
|---|---|
| 95% reads / 5% writes, ≥1µs critical sections | **RWMutex** ✅ |
| Roughly balanced, or hot writes | **Mutex** (lesson 13) |
| Single primitive, no struct invariants | **atomic** (lesson 16) |
| Mostly-immutable snapshot replaced wholesale | **`atomic.Pointer[T]` + COW** |

For a flag cache where the *entire* map is replaced on each push, `atomic.Pointer[map[string]bool]` is even cheaper than RWMutex — readers never lock. RWMutex is right when you mutate *in place*.

## Pitfalls in this scenario

- **Don't upgrade locks**: holding `RLock` and trying `Lock` deadlocks. If a read needs to escalate to a write (lazy initialization, fill-on-miss), release the read first, take the write, then re-check the state.
- **Holding `RLock` during I/O**: a single reader doing a slow operation while holding RLock blocks any pending writer, which in turn blocks all subsequent readers. Keep critical sections short — copy the value out and operate on the copy.
- **Mutex.Mutex vs RWMutex on a hot map**: at very high read rates, RWMutex's bookkeeping atomics can become the bottleneck themselves. Benchmark before assuming RWMutex is faster.
- **Same copy bug as Mutex**: pass `*FlagCache` by pointer always.

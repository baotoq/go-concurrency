# 12 — sync.WaitGroup · E-Commerce

## Scenario: Parallel shipping-rate quote across carriers

A user lands on the shipping step. Your backend asks 6 carriers (UPS, FedEx, USPS, DHL, Canada Post, OnTrac) for live rates. You need **all** results before rendering the dropdown — but you want them **in fixed order** (UPS first, FedEx second, …) regardless of which carrier responds first.

## Pattern fit

`sync.WaitGroup` is exactly "wait for N goroutines to finish." Pair it with index-based slice writes (each goroutine owns its slot — no mutex needed) for ordered results:

```go
func QuoteAll(ctx context.Context, c Cart, carriers []Carrier) []Quote {
    quotes := make([]Quote, len(carriers))
    var wg sync.WaitGroup
    for i, carrier := range carriers {
        wg.Add(1)
        go func() {
            defer wg.Done()
            quotes[i] = carrier.Quote(ctx, c)   // each goroutine: own slot
        }()
    }
    wg.Wait()
    return quotes
}
```

This is the **`ParallelMap`** pattern from the exercise, applied to real fan-out work. Each slot is exclusively owned by one goroutine; no shared mutable state; no lock.

## Where else WaitGroups show up in commerce

- **Cart hydration**: load items, prices, promos, shipping options in parallel; render after all complete.
- **Order page**: order details + payment status + shipment status + invoice URL — all four in parallel.
- **Bulk price update**: kick off N updaters, wait for all before swapping the price catalog.
- **Graceful shutdown**: every long-running worker `wg.Add(1)` at start, `wg.Done()` on exit. Main goroutine `wg.Wait()` before exiting the process.

## Pitfalls in this scenario

- **Add inside the goroutine** is the classic race: `go func() { wg.Add(1); ...; wg.Done() }()` — the `Wait()` may run before `Add(1)` and return immediately. Always `wg.Add` *before* the `go`.
- **Forgetting `defer wg.Done()`**: if `carrier.Quote` panics on a malformed response, `Wait` hangs forever and the entire shipping page never renders. Always `defer`.
- **Reusing a WaitGroup before Wait returns** is undefined. One `WaitGroup` per logical batch.
- **No error handling in this shape** — `Quote` swallows errors via zero-value structs. For "first error cancels the rest," use `errgroup` (lesson 19).
- **No timeout** — pair with `context.WithTimeout` so a single hung carrier doesn't gate the whole quote.

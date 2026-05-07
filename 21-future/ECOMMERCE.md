# 21 — Future / Promise · E-Commerce

## Scenario: Eager-load checkout dependencies before the user clicks "Pay"

When a user lands on the cart review page, you *know* they're likely to click "Pay" within 5–15 seconds. The pay action needs:

- a **fresh tax recalculation** (~120ms)
- a **fraud risk score** (~80ms)
- a **shipping rate lock** (~150ms)

You can start those three computations the moment the cart page loads. By the time the user clicks "Pay," the results are likely already done — so the click feels **instant**. But you don't want to *block* the cart page render on them either.

## Pattern fit

A `Future[T]` is exactly "kick off work now, take the result later":

```go
type CheckoutFutures struct {
    Tax      *Future[TaxQuote]
    Fraud    *Future[RiskScore]
    Shipping *Future[ShipQuote]
}

func PrewarmCheckout(ctx context.Context, cart Cart) CheckoutFutures {
    return CheckoutFutures{
        Tax:      GoFuture(func() TaxQuote   { return tax.Quote(ctx, cart) }),
        Fraud:    GoFuture(func() RiskScore  { return fraud.Score(ctx, cart) }),
        Shipping: GoFuture(func() ShipQuote  { return ship.Lock(ctx, cart) }),
    }
}

// Cart page renders immediately; futures run in background.
// On Pay click:
func PayHandler(f CheckoutFutures) {
    tax  := f.Tax.Wait()       // already done — ~0ms
    risk := f.Fraud.Wait()
    ship := f.Shipping.Wait()
    // ...
}
```

The cart render is unaffected; the pay click drops from 350ms to ~5ms because the work is already in flight or finished.

## Other commerce futures

- **Search predictions while user types**: kick off prefetch for the predicted result on each keystroke; if they pick that prediction, the result page is instant.
- **PDP image variants prewarm**: when a user opens a product, eagerly start signing zoom-image URLs — `Wait` only when they actually click zoom.
- **Recommendation prefetch** for a logged-in user upon page open.
- **Wallet balance** prefetched when the checkout page loads.

## Future vs goroutine-with-result-channel vs errgroup

| | Use |
|---|---|
| **goroutine + chan** | Streams of values |
| **errgroup** | Several parallel calls, all required, fail-fast |
| **Future** | Single one-shot result, retrieved later, possibly never |

Futures shine when **the consumer is decoupled in time** from the producer.

## Pitfalls in this scenario

- **Cancellation isn't built-in** in this minimal version. If the user closes the cart page without paying, your three goroutines complete pointlessly. Real production: pass a cancellable `ctx` into the future and tie it to the user's session.
- **The result is shared**. If `Wait()` returns a `*TaxQuote` and the pay handler mutates it, a parallel "show tax preview" caller sees the mutation. Treat results as immutable, or copy.
- **Wasted work** on bounce traffic: if 60% of users open cart and never click pay, you're doing 60% wasted upstream calls. Measure conversion before turning this on for everything.
- **Result coherence**: if cart contents change between prewarm and pay, your prefetched tax quote is stale. Key the futures by `cartHash` and re-run on change.

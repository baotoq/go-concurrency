# 05 — Context & Cancellation · E-Commerce

## Scenario: Customer abandons checkout mid-request

The customer hits **"Apply 10 promo codes"** and your backend kicks off:

1. Promo-engine RPC for each code
2. Tax recalculation
3. Shipping estimate refresh
4. Cart-total persistence

The customer hits **back** in their browser 200ms later. The TCP connection drops. Without context propagation, your goroutines keep running — burning CPU, hammering the promo service, writing stale data back to the cart.

## Pattern fit

`context.Context` is the *only* idiomatic way to say "stop, the work is no longer wanted":

```go
func ApplyPromos(ctx context.Context, cartID string, codes []string) error {
    ctx, cancel := context.WithTimeout(ctx, 800*time.Millisecond)
    defer cancel()

    for _, code := range codes {
        if err := ctx.Err(); err != nil {
            return err               // bail early
        }
        if err := promoClient.Validate(ctx, code); err != nil {
            return err               // RPC respects ctx automatically
        }
    }
    return cartRepo.Recompute(ctx, cartID)
}
```

The HTTP server cancels the request context when the client disconnects. Every downstream RPC observes `<-ctx.Done()` and short-circuits. CPU and downstream load drop to zero within milliseconds.

## Other commerce hot-spots for context

- **Search-as-you-type**: each new keystroke cancels the previous search context.
- **Order-list pagination**: navigating to page 3 cancels the in-flight page-2 query.
- **Webhooks**: every outbound webhook gets a per-attempt deadline.
- **Background jobs**: graceful shutdown propagates a cancellation through every worker.

## Pitfalls in this scenario

- **Forgetting `defer cancel()`** leaks the timer goroutine attached to `WithTimeout`. Per-request leaks add up at scale.
- **Storing `ctx` in a `Cart` struct** is the classic anti-pattern — context is per-request lifetime, not per-entity lifetime.
- **Long DB transactions that don't accept context** (some old drivers): the customer hangs up, but your transaction holds row locks for 30 seconds. Use drivers that wire `ctx` into the protocol.
- **`context.Background()` inside a request handler**: you just severed cancellation. Pass the request context all the way down.

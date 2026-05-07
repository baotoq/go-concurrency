# 23 — Or-Channel · E-Commerce

## Scenario: Unifying multiple cancel signals on a long checkout

A checkout submission can be aborted for many reasons — and the order-builder goroutine has to honor any one of them:

1. **Request context** — the user navigated away or closed the tab
2. **Per-request deadline** — a 10s SLO timeout
3. **Global drain signal** — Kubernetes is about to terminate this pod
4. **Fraud-engine stop** — the async fraud scoring just flagged this user, abort everything in flight
5. **Inventory-changed broadcast** — an item the user is buying just sold out elsewhere

You can put up to ~3 cases in a `select`, but here you have 5+ "done" channels of differing origins. Many of them are `<-chan struct{}` (close-on-signal) — perfect for `Or`.

## Pattern fit

`Or(channels ...) <-chan struct{}` collapses them into a single done-channel that fires when **any** input fires:

```go
func ProcessCheckout(
    ctx context.Context,
    deadline <-chan struct{},
    drain   <-chan struct{},
    fraud   <-chan struct{},
    invChange <-chan struct{},
    cart Cart,
) error {
    abort := Or(ctx.Done(), deadline, drain, fraud, invChange)

    for _, step := range checkoutSteps {
        select {
        case <-abort:
            return errors.New("checkout aborted")
        default:
        }
        if err := step(ctx, cart); err != nil { return err }
    }
    return nil
}
```

One channel to watch, no matter how many sources of "stop." Composable: pass `abort` to any helper, and that helper now also respects every cancel reason.

## Why not just `select` over all five?

You can — for a fixed, small N. But:

- **Variable N**: if the list of abort reasons is built at runtime (per-feature flags, per-tenant rules), `select` cases are fixed at compile time and won't work.
- **Composition**: `abort` becomes a single value you can return from a function, store on a struct, or pass into a library that takes one `<-chan struct{}`.
- **Reusability**: you build "first-of-many" once, use it everywhere.

## Other commerce or-channel uses

- **Search query lifecycle**: cancel on user typing again OR result ready OR tab close OR backend timeout.
- **Live-shopping stream**: end on stream-ended OR moderator-stop OR system-shutdown OR user-leave.
- **Polling job**: stop on ctx cancel OR explicit stop OR config-disabled flag flip.
- **Multi-region failover**: pick the first region whose "ready" channel closes.

## Pitfalls in this scenario

- **No values, only signals**: `Or` carries `struct{}` — only the *closing* matters. Don't try to receive a value.
- **Goroutines per call**: each call to `Or` spawns goroutines proportional to N (recursion). For N=5, trivial. For N=10,000, expensive. Pre-build one shared abort channel for hot paths.
- **Inputs must be close-only**: if any input *sends* but never closes, the recursion blocks. Use `Or` for cancel/done signals, never for data channels.
- **Don't nest forever**: if you keep calling `Or(prevAbort, newReason)` to add reasons over time, you grow a goroutine tree on every call. Build the full list once.

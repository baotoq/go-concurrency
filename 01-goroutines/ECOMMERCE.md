# 01 — Goroutines · E-Commerce

## Scenario: Post-checkout side-effects

A customer just clicked **"Place Order"**. The synchronous response only needs to confirm the order was persisted — but the system also has to:

- send the **order confirmation email**
- push an **invoice PDF** to S3
- emit an **`order.placed` event** to Kafka
- decrement **inventory cache** in Redis
- call the **fraud risk** scoring service
- update the **loyalty points** ledger

If you do all six in series, the customer waits 2-3 seconds while the spinner spins. Most of that time is I/O the user does not need to wait for.

## Pattern fit

`go` keyword + `sync.WaitGroup` is exactly the right size for this:

```go
func PlaceOrder(ctx context.Context, o Order) error {
    if err := orderRepo.Save(ctx, o); err != nil {
        return err
    }

    var wg sync.WaitGroup
    wg.Add(5)
    go func() { defer wg.Done(); mailer.SendConfirmation(ctx, o) }()
    go func() { defer wg.Done(); invoices.Upload(ctx, o) }()
    go func() { defer wg.Done(); events.Publish(ctx, "order.placed", o) }()
    go func() { defer wg.Done(); inventory.Decrement(ctx, o.Items) }()
    go func() { defer wg.Done(); loyalty.Award(ctx, o.UserID, o.Total) }()
    // wg.Wait() in a background goroutine if we don't want to block the HTTP response
    return nil
}
```

Order persistence stays on the critical path (the user must know it was saved). Everything else fans out.

## What goes wrong if you don't

- **Serial execution**: latency = sum(all calls). With 5 calls at ~200ms each, the customer waits 1s+.
- **Single retry stalls everything**: a flaky email provider blocks invoice upload for no reason.
- **Coupling**: a failure in loyalty points should not roll back the order — separate goroutines make that boundary obvious.

## Pitfalls in this scenario

- **Don't fire-and-forget without a WaitGroup** if the request handler returns and your serverless function exits — the goroutine is killed mid-flight. Either wait, or hand the work to a durable queue.
- **Each side-effect must be idempotent**. A retry from Kafka or the user double-clicking "Place Order" must not double-charge loyalty points or send two emails.
- **Pre-Go 1.22 loop variable bug**: `for _, item := range o.Items { go func() { ship(item) }() }` shipped the same item N times. Always pass loop vars as args (or use Go 1.22+).
- **Fraud check is a real candidate for being synchronous**, not a goroutine — if it must block the order, do not detach it.

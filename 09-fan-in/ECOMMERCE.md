# 09 — Fan-In (Merge) · E-Commerce

## Scenario: Unified inventory feed from N warehouses

You sell from 6 warehouses (US-East, US-West, EU-Central, UK, JP, AU). Each one publishes a real-time stock-change stream — some via MQTT, some via Kafka, some via a polled REST endpoint. The pricing-and-availability service needs **a single ordered-ish stream** of `StockChange` events to update the master inventory.

You already have one goroutine per warehouse producing a `<-chan StockChange`. Now you need to merge them.

## Pattern fit

`Merge(ins ...<-chan StockChange) <-chan StockChange` collapses N streams into one. The downstream pipeline doesn't know or care which warehouse a given event came from — it just consumes.

```go
usEast := warehouseStream(ctx, "us-east")
usWest := warehouseStream(ctx, "us-west")
euC    := warehouseStream(ctx, "eu-central")
uk     := warehouseStream(ctx, "uk")
jp     := warehouseStream(ctx, "jp")
au     := warehouseStream(ctx, "au")

allChanges := Merge(usEast, usWest, euC, uk, jp, au)

for change := range allChanges {
    masterInventory.Apply(change)
}
```

## Pairs naturally with fan-out

Lesson 08 spreads work across N workers; each worker emits a `<-chan Result`. Lesson 09 merges those N result channels back into one. **fan-out → process → fan-in** is the canonical commerce ETL shape.

## Other commerce merges

- **Multi-PSP webhooks**: Stripe, Adyen, PayPal each post webhook events; merge into one "payment-event" stream that updates orders.
- **Multi-region Kafka consumers** producing one logical event log.
- **Multiple shipping carriers' tracking-update streams** merged into a single "fulfillment events" feed.

## Pitfalls in this scenario

- **Order is non-deterministic**. If a SKU goes from 5→4→3 across warehouses' streams, you may merge them as 5→3→4. Inventory writes must be idempotent and last-write-wins by `(sku, ts)`, not by arrival order.
- **Static input list**: `Merge(...)` fixes its inputs at call time. If a 7th warehouse comes online next week, you need lesson 11 (Bridge) — channel-of-channels — to pick up new streams without restarting.
- **Close discipline**: merged output must close only after **every** input is closed and drained. The exercise's `WaitGroup`-then-close pattern is exactly right.
- **One slow input blocks nothing else**: each input has its own goroutine forwarding to `out`. That's the win.

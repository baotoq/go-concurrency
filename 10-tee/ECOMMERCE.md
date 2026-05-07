# 10 — Tee · E-Commerce

## Scenario: Order events to fulfillment AND audit log

Every `OrderPlaced` event needs to flow to two consumers, both of which must see **every** event:

1. **Fulfillment service** — picks, packs, ships
2. **Audit / compliance log** — append-only, regulatory, SOX

You can't let one consumer drain the channel from under the other, and you absolutely cannot drop audit records.

## Pattern fit

`Tee(in) -> (out1, out2)` mirrors every value to both consumers. Each value is delivered to *both* before tee moves on.

```go
orders := orderPlacedEvents(ctx)            // generator
toFulfill, toAudit := Tee(orders)

go fulfillmentWorker(toFulfill)
go auditWriter(toAudit)
```

Two pipelines now run on the same data. Neither side can starve the other.

## Why not a pub/sub bus for this?

For an external multi-team system, yes — Kafka with two consumer groups. But inside one process (e.g. an order ingest service), Tee is a 20-line solution with no extra infra. The same shape works for:

- **Cart updates** mirrored to "live UI websocket push" + "session persistence"
- **Search queries** mirrored to "results pipeline" + "query log for ML training"
- **Price changes** mirrored to "frontend cache invalidator" + "competitive-pricing analytics"

## Pitfalls in this scenario

- **A slow audit writer paces fulfillment.** Tee blocks on each send to both outputs, so the slowest consumer sets the pace. If audit is going to S3 and S3 is slow, fulfillment also slows. **Mitigation**: buffer one or both outputs, or wrap the slow side in a worker pool with its own queue.
- **Mutable shared values are dangerous.** If `OrderEvent` contains a `*Order` pointer and the fulfillment side mutates it, the audit side sees the mutation — which silently corrupts your "what really happened" log. Send copies or treat the events as immutable.
- **Both outputs must close** when input closes. Easy to miss the second `defer close`. The exercise pattern shows the right shape.
- **For three+ consumers, generalize to multi-tee** or use a real pub/sub. Don't chain tees — you'll drown in goroutines.

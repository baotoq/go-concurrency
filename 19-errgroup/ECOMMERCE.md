# 19 — errgroup · E-Commerce

## Scenario: Order-detail page composition

Rendering `/orders/{id}` requires four parallel calls:

- **order header** from Postgres
- **line items** from the catalog service
- **shipment status** from the fulfillment service
- **invoice URL** from the billing service

If **any** of them fails, the page can't render — there's no point completing the other three. Worse: leaving them running wastes the customer's bandwidth, your network, and the downstream services' capacity.

## Pattern fit

`errgroup` is `sync.WaitGroup` + first-error capture + sibling cancellation, all in one:

```go
g, ctx := WithContext(r.Context())

var (
    header   OrderHeader
    items    []LineItem
    shipment Shipment
    invoice  string
)

g.Go(func() error { var err error; header, err = orderRepo.Header(ctx, id); return err })
g.Go(func() error { var err error; items, err = catalog.Items(ctx, id); return err })
g.Go(func() error { var err error; shipment, err = fulfillment.Status(ctx, id); return err })
g.Go(func() error { var err error; invoice, err = billing.InvoiceURL(ctx, id); return err })

if err := g.Wait(); err != nil {
    return err   // first failure surfaced; in-flight siblings cancelled via ctx
}
```

When `catalog.Items` errors, `ctx` cancels — the in-flight `fulfillment.Status` and `billing.InvoiceURL` HTTP calls observe `<-ctx.Done()` and return early. No wasted work, no orphan goroutines.

## Other commerce errgroup uses

- **Checkout pre-flight**: validate cart + tax + shipping + promo codes in parallel; any failure aborts the whole submit.
- **Bulk import job**: process N partitions in parallel; if one corrupt partition errors, stop the whole import (don't half-publish).
- **Health check aggregator**: ping DB, Redis, Kafka — first failure marks pod NotReady.
- **Multi-region read fan-out**: if any region's read fails, the others must also stop.

## errgroup vs WaitGroup (lesson 12)

- **WaitGroup**: "wait for all to finish, errors don't matter" (parallel rate quotes from carriers — partial results are OK).
- **errgroup**: "wait for all to finish OR fail-fast on first error, cancelling siblings."

If the order page must show *partial* results when one service is down, **don't** use errgroup — that's a different shape (per-section graceful degradation, see lesson 04).

## Pitfalls in this scenario

- **`g.Wait()` returns only the first error**. If you need to log all, capture them inside each `Go` (slice + mutex) before returning.
- **Sibling cancellation requires every callee to honor ctx**. A blocking DB driver that ignores `ctx` keeps running even after the group cancelled — your latency stays high.
- **Don't wrap the whole HTTP request handler's ctx**: `WithContext` returns a child ctx; the child cancels on first error, but the parent (request) ctx is unaffected.
- **Empty group returns nil immediately** — fine, just be aware.

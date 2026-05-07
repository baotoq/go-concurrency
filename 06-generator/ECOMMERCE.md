# 06 — Generator · E-Commerce

## Scenario: Streaming a 2M-row product catalog export

Marketing wants a CSV export of every active SKU with prices, inventory, and category. The catalog has ~2M rows. Loading them all into a slice is a 4GB allocation; streaming row-by-row is the only sensible shape.

Your DB driver gives you `*sql.Rows` (a cursor). You want to feed those rows into a pipeline that **transforms**, **filters**, and **writes to S3** — each in their own goroutine.

## Pattern fit

A generator turns the cursor into a `<-chan Product`:

```go
func ProductsFromDB(ctx context.Context, db *sql.DB) <-chan Product {
    out := make(chan Product, 1024)   // small buffer = smooth, not eager
    go func() {
        defer close(out)
        rows, err := db.QueryContext(ctx, "SELECT ... FROM products WHERE active")
        if err != nil { return }
        defer rows.Close()

        for rows.Next() {
            var p Product
            if err := rows.Scan(&p.SKU, &p.Price, &p.Stock); err != nil { return }
            select {
            case out <- p:
            case <-ctx.Done():
                return                // consumer abandoned us
            }
        }
    }()
    return out
}
```

Once products are on a channel, every other lesson applies: `Pipeline` (07) for `transform → filter`, `FanOut` (08) for parallel image-URL signing, `Tee` (10) for writing to S3 *and* hashing for delta detection.

## Real commerce generator sources

- **DB cursors**: products, orders, customers
- **S3 list iterators**: image manifests, log shards
- **Kafka consumers**: `order.placed`, `inventory.changed` events
- **Paginated REST APIs**: external supplier feeds, marketplace listings
- **CSV/JSONL imports**: bulk price updates from merchandising

## Pitfalls in this scenario

- **Forgetting to close `out`**: the CSV writer ranges over the channel and blocks forever after the last row. The export job hangs.
- **Forgetting to honor `ctx`** on the send: marketing cancels the export at row 1.5M, but your goroutine pushes through to row 2M anyway, holding the DB cursor open the whole time.
- **Eager loading "for simplicity"**: `make(chan Product, 2_000_000)` is just a slice in a trench coat — same memory, same GC pressure.
- **Driver-side row buffering**: even with channel back-pressure, a sloppy DB driver can pre-buffer the entire result set. Verify your driver streams.

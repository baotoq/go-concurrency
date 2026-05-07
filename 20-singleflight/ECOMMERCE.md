# 20 — singleflight · E-Commerce

## Scenario: Cache-stampede on a hero product page

A celebrity tweets about your new product. In the next 2 seconds, 50,000 requests hit `/products/sku-42`. Your Redis cache for `sku-42` is **cold** (just expired or just deployed). Without protection, all 50,000 requests miss cache and slam Postgres + the catalog service simultaneously — instant outage.

You only need *one* of those 50k requests to actually load the product. The other 49,999 should wait for that result and reuse it.

## Pattern fit

`singleflight` deduplicates concurrent identical work by key:

```go
var sf singleflight.Group[string, *Product]

func GetProduct(ctx context.Context, sku string) (*Product, error) {
    if p, ok := redis.Get(sku); ok {
        return p, nil
    }
    return sf.Do("product:"+sku, func() (*Product, error) {
        p, err := catalog.Load(ctx, sku)        // hits DB
        if err == nil { redis.Set(sku, p, 60*time.Second) }
        return p, err
    })
}
```

Out of 50k concurrent callers, **one** runs `catalog.Load`. The other 49,999 wait inside `Do` and receive the same `*Product`. Postgres sees one query. The cache fills. Storm passes.

## Other commerce singleflight wins

- **Promo code lookup** — flash sale, everyone enters `BLACKFRIDAY` simultaneously; one DB hit.
- **Currency rate refresh** — first stale-cache miss triggers one upstream fetch; concurrent callers reuse.
- **Inventory check on a low-stock SKU** — viral product, cache miss; one query, not 1000.
- **User-profile load** at SSO callback when a user opens 6 tabs at once.

## singleflight vs cache vs sync.Once

| | Use |
|---|---|
| **sync.Once** (lesson 15) | One global init — DB pool, geoIP DB |
| **singleflight** | Per-key dedup — caches with many keys, where each cold key needs stampede protection |
| **Cache only** | When you can pre-warm or accept a stampede on cold-start |

The tell for singleflight: "this would be cached, except the cache is cold and a thundering herd is coming."

## Pitfalls in this scenario

- **Identical ≠ idempotent**. If `fn` has side effects (write a row, increment a counter), sharing the result is wrong — only one caller "sent" it. Use it for *reads*, not writes.
- **Errors are shared too**: if the catalog DB is down, all 50k callers get the same error. That's fine here (you'd fail anyway), but if some callers wanted retry-on-failure, singleflight defeats that.
- **Context propagation is awkward**: the first caller's context "wins" — if the first caller cancels, all waiters see the cancel. Real `golang.org/x/sync/singleflight` has `DoChan` + `Forget` to detach. Be aware.
- **Deletion timing**: delete the in-flight entry *after* `fn` finishes but *before* signaling Done, or new callers might piggyback on a stale entry. The exercise pattern handles this.
- **Don't use as your cache**: singleflight collapses concurrent calls; it doesn't *cache* the result. Pair it with Redis/in-process cache for the actual storage.

# 15 — sync.Once · E-Commerce

## Scenario: Lazy initialization of expensive shared resources

Your service needs:

- a **DB connection pool** to the orders Postgres
- a **Redis client** for the cart cache
- a **compiled regex** for SKU validation
- a **loaded GeoIP DB** (~50MB, read once into memory)

Eagerly creating all of these in `main` means slow cold-starts (Lambda, autoscaled pod). You want each to initialize **on first use**, but exactly once even when 200 concurrent goroutines hit it at the same moment during a traffic spike.

## Pattern fit

`sync.Once` (or `sync.OnceValue` / `OnceValues` in Go 1.21+) is the textbook fit:

```go
var (
    geoOnce sync.Once
    geoDB   *geoip2.Reader
    geoErr  error
)

func GeoIP() (*geoip2.Reader, error) {
    geoOnce.Do(func() {
        geoDB, geoErr = geoip2.Open("/data/GeoLite2-City.mmdb")
    })
    return geoDB, geoErr
}

// Or with Go 1.21+:
var GeoIP = sync.OnceValues(func() (*geoip2.Reader, error) {
    return geoip2.Open("/data/GeoLite2-City.mmdb")
})
```

The first caller pays the load cost; the next 199 callers wait for the same load and share the result. No mutex management, no double-checked-locking, no "is it initialized yet?" flag.

## Other commerce one-shot inits

- **Stripe / PayPal SDK clients** that read API keys at startup
- **Currency / locale tables** loaded from disk
- **Connection to the search service** (Elasticsearch / OpenSearch)
- **Compiled HTML templates** for receipt/email rendering
- **Pricing rule engine** parsed from a YAML/JSON DSL

## sync.Once vs singleflight (lesson 20)

- **Once**: one global key, "initialize this exactly once forever." Connection pool, geoIP DB, regex.
- **singleflight**: many keys, "deduplicate concurrent fetches per key, but the next request can fetch fresh." Cache-miss handling for product lookups.

Don't reach for `sync.Once` when you mean per-key memoization with eviction.

## Pitfalls in this scenario

- **`sync.Once` is one-time, no reset.** If your config is hot-reloadable (admin flips a feature flag, you want to re-init the rule engine), `sync.Once` is wrong — use `atomic.Pointer[T]` + COW instead.
- **Errors are awkward** with the original `Do(func())` — you have to capture them in package-level variables. `sync.OnceValues` (Go 1.21+) fixes this; prefer it.
- **Panic during init "consumes" the once**: if `geoip2.Open` panics, the next caller doesn't get a retry — all subsequent calls return immediately with `geoDB == nil`. Either don't panic in init, or use a different primitive that allows retry.
- **Don't copy `sync.Once`** — embed and pass by pointer. `go vet` flags this.

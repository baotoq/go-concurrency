# 17 — Worker Pool · E-Commerce

## Scenario: Order-confirmation email dispatcher

Every confirmed order triggers a transactional email. Volumes are bursty: 30/min off-peak, 5,000/min during a flash sale. Your transactional email provider rate-limits you to 200 concurrent connections. You also need:

- **graceful shutdown** that drains the email queue before the pod terminates (no lost confirmations)
- **predictable concurrency cap** regardless of how bursty orders are
- **long-lived workers** so you're not paying goroutine spawn cost per email

## Pattern fit

A worker pool is the textbook answer for **recurring, long-running, bounded** work:

```go
pool := NewPool(200)
defer pool.Stop()                                    // drains on exit

for ev := range orderConfirmedEvents {
    ev := ev
    pool.Submit(func() {
        sendOrderEmail(ctx, ev)
    })
}
```

200 workers `range` over an internal `chan func()`. `Submit` enqueues. `Stop` closes the channel and waits for in-flight jobs to finish. Bursts queue up; the rate cap is automatic.

## Worker pool vs FanOut (lesson 08) vs Semaphore (lesson 18)

| | When |
|---|---|
| **FanOut** | One-shot batch over a known input channel (resize 100k images then exit) |
| **Worker pool** | Long-lived service that receives work over time (email dispatcher, webhook sender) |
| **Semaphore** | Inline cap on parallelism inside business logic, no separate workers (e.g. `Acquire`/`Release` around an HTTP call) |

For a service that runs forever and accepts an unbounded stream of submissions, **pool** is right.

## Other commerce worker pools

- **Webhook delivery service**: N workers retrying outbound calls to merchant endpoints
- **PDF invoice generator**: each pod has 16 workers doing CPU-bound PDF rendering
- **Image-pipeline daemon**: persistent workers consuming from a Kafka topic of new image uploads
- **Search-index ingester**: workers writing to OpenSearch with bounded parallelism

## Pitfalls in this scenario

- **`Submit` after `Stop`**: undefined. Decide policy upfront — return an error, panic in dev, or drop. The exercise's contract is "don't do it."
- **Bounded vs unbounded queue**: if `Submit` is called from the request handler and the queue is bounded + full, the request stalls (back-pressure to user). For email dispatch, prefer an unbounded internal queue *bounded by your durable upstream* (Kafka consumer lag is your real backstop). Pure unbounded in-process queue + producer faster than consumer = OOM during outage.
- **Slow-jobs starve fast-jobs**: don't share one pool between "fire confirmation email" (fast) and "render 100-page invoice PDF" (slow). Two pools.
- **Graceful shutdown semantics**: `Stop` should let queued work complete before exiting. K8s gives you `terminationGracePeriodSeconds` — make sure your `Stop` call returns inside that window.
- **One job's panic must not kill the worker**: wrap each job in `defer recover()` or you lose a worker per bad job.

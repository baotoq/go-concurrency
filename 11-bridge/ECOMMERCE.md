# 11 — Bridge · E-Commerce

## Scenario: Per-customer event streams during a flash sale

During a flash sale, customers arrive faster than you can pre-plan. Each customer session opens an event stream (page views → add-to-cart → checkout signals) that lives for the duration of their visit, then ends.

The recommendation engine wants **one consolidated stream of all live events** to feed its real-time model. You don't know up front how many customers will be online — so a fixed `Merge(a, b, c, d, …)` won't work.

## Pattern fit

A **session dispatcher** produces a `chan <-chan Event` — every time a new session starts, it sends *that session's event channel* into the outer channel. `Bridge` flattens this channel-of-channels into a single stream:

```go
sessions := newSessionDispatcher(ctx)         // chan <-chan Event
allEvents := Bridge(sessions)                 // <-chan Event

for ev := range allEvents {
    recommender.Observe(ev)
}
```

When a customer logs in, the dispatcher pushes their channel onto `sessions`. When they leave, that channel closes and Bridge moves on to the next. New sessions arriving over time are picked up — no restart needed.

## Other commerce bridge use cases

- **Per-order tracking-update channels**: each shipped order opens a channel that emits scan events (origin / transit / delivered). The fulfillment monitor bridges them all into one feed.
- **Per-warehouse polling iterators**: each warehouse onboarding spins up a polling goroutine that emits a channel. Bridge keeps merging as new warehouses come online.
- **Per-batch import pipelines**: each scheduled import (hourly partner feeds) emits a finite channel; Bridge concatenates them into a continuous stream for downstream stages.

## Bridge vs Merge (lesson 09)

- **Merge**: N is fixed at call time, all N run in parallel. Use when warehouses are known at startup.
- **Bridge**: N grows over time, inner channels processed serially in this simple form. Use when sessions/orders/jobs arrive dynamically.

## Pitfalls in this scenario

- **Serial processing of inner channels**: a session that never closes blocks every later session's events from reaching the recommender. Wrap each session channel with a per-session timeout, or combine Bridge with Merge for parallelism.
- **Closing**: output closes only when the **outer** channel closes AND the last inner channel is drained. The dispatcher must close `sessions` on shutdown — easy to forget.
- **Nil inner channel** blocks forever. The dispatcher must never push a nil — defensive `if ch == nil { continue }` saves a midnight page.
- **Memory growth if inner channels are unbuffered and never read**: a slow recommender holds back every session. Add buffering on inner channels for short bursts.

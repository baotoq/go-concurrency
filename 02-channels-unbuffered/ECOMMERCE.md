# 02 — Unbuffered Channels · E-Commerce

## Scenario: Payment authorization handoff

Checkout has two stages with hard ordering:

1. The **order builder** assembles a payment intent from the cart.
2. The **PSP gateway worker** sends it to Stripe/Adyen and writes back the auth result.

You want exactly one auth in flight per order, and the builder must **not move on** until the gateway has actually accepted the payload — otherwise you risk double-charging if the builder retries while the gateway is still processing.

## Pattern fit

An unbuffered channel is a synchronous handoff: the builder's send returns *only after* the gateway worker has received the intent. That rendezvous is the contract.

```go
intents := make(chan PaymentIntent)   // unbuffered
authed  := make(chan AuthResult)

go gatewayWorker(intents, authed)

intents <- buildIntent(cart)   // blocks until gateway picks it up
result := <-authed             // blocks until gateway responds
```

Backpressure is automatic: if the gateway is slow, the builder is paused. No queue grows. No "oh I thought you got that one already" double-submission.

## When buffered would be wrong

If you used `make(chan PaymentIntent, 100)`, the builder could enqueue 100 intents while the gateway is hung — when it recovers, you get 100 authorizations in a burst, possibly during the customer's retry, possibly across stale cart state.

## Pitfalls in this scenario

- **Send on closed = panic**: if a "shutdown" signal closes `intents` while the builder is still sending, your checkout API panics. Only the *builder* (sender) should close, and only when it's done.
- **Range over a never-closed channel** leaks the gateway worker forever after the last cart. Always close on graceful shutdown.
- **Don't use this for fire-and-forget side effects** (emails, analytics). Use buffered + drop, or a worker pool. Unbuffered is for things where the *handoff itself* matters.

---
status: accepted
build: [3482]
---

# Erasure removes the customer from an unsettled store order delivery

Amends [[0021-gdpr-erasure-and-export]] and
[[0324-a-stores-order-delivery-is-a-receipt-once-it-is-settled]] (what an Erasure and a Privacy
request reach).

## Context

ADR 0324 keeps a Store order delivery that waits or has failed, with its order, until it settles, for as
long as that takes: behind a paused Connection, or failed until a Member retries or discards it. The order
names its customer: their email address and whatever else of them the store sends. Neither an Erasure
nor a Privacy request looks at deliveries, so a person erased while one of their orders waits stays in
the database for as long as the delivery does.

The Order itself already survives an Erasure without its person: it keeps its amounts and the shop's
`order_id` and loses its Contact (ADR 0064). An Order never creates a Contact, so a delivery applied
after an Erasure becomes an Order of no known Contact, not the erased person back. Deleting the delivery
instead would lose the Order's revenue unless a reconciliation fetched it again; keeping the customer
would let the data outlive the Erasure, which a store's own deadline does not allow (Shopify asks an app
to act on a customer's redaction within 30 days).

## Decisions

- **An Erasure and a Privacy request remove the customer from every unsettled delivery of the address.**
  Every field that names the customer goes from the delivery's order (email, name, phone, address); its
  lines, amounts and `order_id` stay. The delivery stays waiting or failed and settles as any other: once
  applied, its Order is one of no known Contact (ADR 0064).
- **A delivery is found by a hash of its customer's email**, written when the delivery arrives and
  cleared with the order when it settles. It lives no longer than the order it points to, so it is not
  the tombstone ADR 0021 refuses.
- **The Privacy request lookup counts unsettled deliveries** of the address beside the other counts,
  never their content (ADR 0141).

---
build: [3368, 3369, 3370, 4001]
---

# A Business event delivery is a receipt once it is settled

Builds on [[0215-facts-are-kept-and-a-visitor-nobody-identified-is-forgotten]] and
[[0294-direct-business-events-and-imports-share-a-connection]] (the life of a delivered order, a paused
Connection and the recovery of a failed one).

## Context

What a Connection receives arrives as a Business event delivery
([[0357-what-a-connection-receives-is-a-business-event-delivery]]), a store's order for one: it is kept, verified
and normalized, until its effects commit. With no end to its life, a settled delivery would stay for ever, and one
still waiting or failed would keep the customer's order (their address and the totals) for ever too. A delivery may
also end in a Conflict: a report that disagrees with a completion another reporter accepted, or is in another
currency than its Order ([[0386-a-stores-order-report-is-compared-with-what-is-known-of-the-order]]). It would leave
its store in Needs attention for good if nothing could clear it. And every verified fact has to be kept before it is
acknowledged (ADR 0294), a paused Connection's too, though a store cannot simply be refused: Shopify retries a
failed delivery for four hours and then deletes the subscription.

## Decisions

- **A settled delivery is a receipt.** The Order holds the fact; a delivery that was applied, refused as
  invalid, found in Conflict or discarded keeps no order data and ends 30 days after it settled, as every
  receipt does (ADR 0215).
- **A waiting or failed delivery is kept until it settles**, with its order data, for as long as that
  takes: nothing settles it by age, since a reconciliation window may no longer cover its order.
- **A member who manages Connections settles what failed or conflicts.** A failed delivery can be retried
  or discarded, which drops its order data; a Conflict can be acknowledged, which keeps the fact already
  accepted. Each is in the Audit log, and the store leaves Needs attention when none of its deliveries is
  failed or unacknowledged.
- **A paused Connection keeps what arrives.** Pausing stops what the Connection does, not what it hears: a
  delivery is acknowledged, kept and left waiting, and processed when the Connection resumes. A
  reconciliation after the resume finds the same orders and adds nothing.
- **Deleting a Connection settles every unsettled delivery of it**, in the same transaction: the one exception to
  keeping it until it settles. Nothing would process it after that, and no Member could retry or discard it, so it
  would keep the customer's order for good. A waiting or failed one is discarded, as a Member's discard does it, and
  a Conflict nobody acknowledged is settled with nobody named as having acknowledged it. Nothing is recorded and no
  Automation starts. They end 30 days later, as any settled delivery does. The deletion says first how many
  deliveries it discards.

## Considered options

- **A paused Connection that answers with success and drops what arrives.** We did this and dropped it: the next
  reconciliation fetched the order late.

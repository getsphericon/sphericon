---
status: accepted
build: [3368, 3369, 3370, 4001]
---

# A store's order delivery is a receipt once it is settled

> **Amended by [[0386-a-stores-order-report-is-compared-with-what-is-known-of-the-order]]:** a Conflict is a report that disagrees with a completion
> another reporter accepted, or is in another currency than its Order.

> **Amended by [[0357-what-a-connection-receives-is-a-business-event-delivery]]:** the delivery is a Business event
> delivery, whatever it carries.

Amends [[0215-facts-are-never-deleted-by-age]] and
[[0294-direct-business-events-and-imports-share-a-connection]] (the life of a delivered order, a
paused Connection and the recovery of a failed one).

## Context

A store's order arrives as a delivery that is kept, verified and normalized, until its effects commit to
the Order. Nothing deleted a delivery: a settled one stayed for ever, and one still waiting or failed kept
the customer's order (their address and the totals) for ever too. A Conflict, a verified order that
disagrees with a fact already accepted, ended the delivery and left its store in Needs attention for good,
since nothing could clear it. A paused Connection answered the store with success and dropped the order,
which the next reconciliation fetched late; ADR 0294 had asked for every verified fact to be kept before
it is acknowledged. A store cannot simply be refused instead: Shopify retries a failed delivery for four
hours and then deletes the subscription.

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

## Amendment: the deletion of its Connection

The one exception to keeping a waiting or failed delivery until it settles is the deletion of its
Connection. Nothing would process it after that, and no Member could retry or discard it, so it would keep
the customer's order for good.

- **Deleting a Connection settles every unsettled delivery of it**, in the same transaction. A waiting or
  failed one is discarded, as a Member's discard does it, and a Conflict nobody acknowledged is settled
  with nobody named as having acknowledged it. Nothing is recorded and no Automation starts.
- **They end 30 days later**, as any settled delivery does.
- **The deletion says first how many deliveries it discards.**

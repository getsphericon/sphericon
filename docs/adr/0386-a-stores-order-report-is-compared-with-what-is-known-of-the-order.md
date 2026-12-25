---
status: accepted
build: done
---

# A store's order report is compared with what is known of the order

> Amends [[0064-revenue-is-read-from-order-events-and-credited-to-the-last-clicked-message]],
> [[0249-a-repeated-order-fact-repeats-its-lines]],
> [[0294-direct-business-events-and-imports-share-a-connection]],
> [[0324-a-stores-order-delivery-is-a-receipt-once-it-is-settled]] and
> [[0350-each-subscription-and-import-stream-keeps-its-own-state-and-runs-in-the-background]].

## Context

A store's order changes after it is paid: an edit, a refund, a cancellation. A Connection's adapter
keeps no state, so each webhook, import page and reconciliation reports the whole paid order as it
stands, with the service's `updated_at`, its cancellation time and its refunds. The app recorded only
the completion, and read a changed total as a Conflict.

## Decisions

- **The same order Events as the external API's.** A report adds what is new of the order as `Order
  Completed`, `Order Updated`, `Order Refunded` (one per refund, its `refund_id` the store's) and `Order
  Cancelled`, so revenue, Conditions, Automations and Rules read a store's refund as one reported through
  the API. There is no second model of a refund.
- **The app keeps what the reports made known** in a row for each order: the purchase (currency, total
  before refunds and lines) and the service's `updated_at` of it. It is written
  in the transaction that publishes the Events, under the Workspace's orders lock, so reports processed
  at one moment give what one after the other gives. It holds no personal data and lasts as long as the
  Order does.
- **Only the total, the currency and the lines are compared.** A product id, variant id or name that
  became empty is no change: a line takes it from the line at the same place when every product id,
  variant, SKU and name it still has is that line's. A report older than the purchase known changes nothing of it; of two of one
  second that differ, the one read last stands, and one read before with that `updated_at` changes
  nothing. A correction is dated by the service's `updated_at`, and just after the fact it replaces when
  both fall in one second.
- **Refunds are only added, by their id, from any report**, an older one too. The first time known of a
  refund and of a cancellation stands, and a cancellation is final. An order has one cancellation,
  whoever reports it: a further `Order Cancelled` of it, from the API or a Connection, is a repeat
  whatever its time.
- **A later fact creates no Contact.** It is of the Contact the report names when the Workspace holds
  them, and of nobody otherwise, so a report read after an Erasure does not bring the person back.
- **An order not taken leaves nothing.** A past order of someone the Workspace does not know is ignored
  as before (a Backfill creates no Contact), and a later report of it is read as the first. An order
  another reporter's completion is accepted for is not ignored: its report adds to it, of nobody.
- **What a read of the past brings is history.** An import records every fact as a Backfill; a
  reconciliation and a webhook record as a Backfill a fact older than their window (ADR 0044). On the
  first report of an order whose completion is a Backfill, a refund or a cancellation dated `updated_at`
  is one too: a service that keeps no time of them gives that. A time ahead of the app's clock is read
  as now.
- **A Conflict is left for what the app cannot take.** A first report that disagrees with a completion
  another reporter accepted, in amount, lines or time, still adds its refunds and cancellation; its
  purchase is not kept as known, so the next newer report states it as an `Order Updated`. A report in
  another currency than its Order, which is fixed at completion, adds nothing, the first report
  included. A webhook's Conflict is a delivery a Member sees and settles; an import and a reconciliation
  go on past one and show none.

## Consequences

- Of two reports with one `updated_at` that differ, the one processed last stands, so processing them in
  the reverse order of their reading keeps the older one until the order changes again.
- A refund made at the very moment of `updated_at`, on the first report of an old order, starts nothing.

## Rejected

- **State in the adapter** that names what changed: each Provider would keep its own store, and a lost
  answer would lose a refund.
- **A store-only refund record**: two meanings of one money fact.
- **Comparing with the Order and its Movements**: they are built by a job after the Event is accepted, so
  a report would be compared with a past that is not written yet.

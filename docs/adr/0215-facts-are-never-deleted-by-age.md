---
build: [2247, 2248, 2249, 2250, 2251, 2252, 2253, 2254, 2255]
---

# Facts are never deleted by age

## Context

The app deleted analytical Events past a per-Instance window (`SPHERICON_EVENTS_RETENTION`, 400
days by default) and kept the evidentiary ones (consent proof, permanent bounces, unsubscribes). It did the same to
Outbound messages (`SPHERICON_MESSAGES_RETENTION`), freezing a Broadcast's figures into `broadcast_figures` and
folding an Automation's old messages into `automation_figures` before deleting them. Both windows
drew machinery after them: a horizon every report checked (machine opens unknown before it, the
Clicks by link note, Segment conditions capped by it), the analytical and evidentiary split with a
partial index rebuilt each time the kept list grew, Withdrawal tombstones, an expired short-link
page, and a window inherited by Rule Firings, Skipped entries, Notify rows, the Erasures stream and
the receipts. With a short window, the SMS and Telegram Received figures dropped without a word.

A Contact's history is what the app is for: Segments, Triggers, reports and the Contact's page all
read it, as a customer data platform does. Marketing automation keeps it by default: Klaviyo states
"We don't have any data retention limits"
([Klaviyo](https://developers.klaviyo.com/en/docs/using_data_in_klaviyo)), Customer.io evaluates
segment conditions on data "no matter how old it is"
([Customer.io](https://docs.customer.io/messaging/people/filtering-logs/)), and the open-source
peers delete no identified person's events by age. Where a product caps history (an analytics or CDP
plan tier), it caps it for cost.

## Decisions

- **No fact row is deleted by age.** Events, Outbound messages, Skipped entries, Rule Firings,
  Notify and Notice rows and Suppressions are never deleted for being old. What
  else acts on them stays as decided: an Erasure deletes or anonymises what names its Contact (ADR
  0021), a refusal of engagement tracking deletes the Contact's past opens and clicks (ADR 0120),
  and the deletion of a Workspace erases its rows once its window ends (ADR 0043). The Audit log
  keeps the Enterprise retention a Workspace sets for it (ADR 0022).
- **Nothing is configurable about it.** `SPHERICON_EVENTS_RETENTION` and
  `SPHERICON_MESSAGES_RETENTION` and their jobs are removed, not defaulted to "forever": a window a
  Self-hoster may turn on would keep every horizon check in every report, for a mode nobody runs.
- **Machinery that existed only because rows were deleted goes with them:** the analytical and
  evidentiary split (`KeptActions`, the expirable-Event predicate and its partial index), the
  horizon (`HorizonAt`, `Kept`, the retention days and kept days in the contracts and the console),
  `pruned_message_tracking`, `broadcast_figures` and `automation_figures` (reports count the rows
  again), Withdrawal tombstones (the withdrawal stays on the message it names) and the page an
  expired short link led to (a short link keeps working). A machine-open count is always known.
- **Receipts end after 30 days**, a constant, a store's settled order delivery among them (ADR 0324). A redelivered fact that has an Event is refused by
  `events (workspace_id, source_id)` for as long as the Event lives; a receipt matters only for a
  fact with no Event, and a provider redelivers within hours or days. A redelivery later than that
  runs again: a fact with no Event (an inbound STOP with no time of its own counts as new), and an
  Event an Erasure scrubbed of its `source_id`.
- **An `Idempotency-Key` is kept 24 hours, not as a fact.** It is the external API's, held in its
  own store with the first answer (ADR 0222), and the Transactional send's Outbound message holds
  no key of the client's: the message is kept, the key is forgotten.
- **Test send receipts are kept**, as the sends they identify are: no window filters the match of a
  callback, and Erasure still deletes them.
- **Inbound text stays in its Event.** `sms.received` and `telegram.received` keep their text (cut
  at `MaxReceivedText`), and Erasure deletes the Event with it.
- **Counters kept for speed stay.** An On-site form's daily rollup (ADR 0095) and the open and click
  stamps on an Outbound message (ADR 0053) stand on read speed, not on Events expiring.
- **A Mailbox provider record is never deleted** (ADR 0185). The daily sweep, which read every
  delivery Event to delete unnamed records, goes; the hourly lookup reads the delivery Events
  recorded in its last hours by when they were recorded, so a backfilled one is found too.
- **`events` is not partitioned.** A unique key must hold the partition key, which breaks
  `source_id` deduplication, and partitioning gains most where old partitions are dropped. A slow
  query over the whole history gets an index first; at hundreds of millions of rows the question is
  reopened, with a separate analytical store weighed before partitioning.

## Considered options

- **Keep the windows, default them to forever** (rejected): two modes, one untested, and every
  report keeps its horizon.
- **Fold old rows into stored figures** (rejected): we did this and dropped it. The freeze bought one row per send at
  the price of a second reporting path and a moment after which a Broadcast's figures cannot be
  recomputed.
- **Delete inactive Contacts on a schedule** (rejected): who is inactive differs by Workspace, so the
  Contacts of a Segment are erased by hand (ADR 0283).

## Consequences

- A Segment condition, a Trigger filter and every report read the whole history; the notes about a
  capped window leave the console and the contracts.

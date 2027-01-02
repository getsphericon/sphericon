---
build: [2247, 2248, 2249, 2250, 2251, 2252, 2253, 2254, 2255, 4536]
---

# Facts are kept, and a Visitor nobody identified is forgotten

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

That history is of people the Workspace knows. A Visitor who never becomes a Contact has none that a Segment, a
Condition or an Automation reads: only counts over the whole Workspace do. After a year the tracker's cookie
has ended too, so its browser cannot join the Visitor to a person any more. A platform behind an Event source may keep
its `anonymousId` longer; a person it names after the period starts with no earlier history. What is left is data about somebody's behaviour
kept with no use for it, and a company in the EU has to name a period. Products that tell the two apart end the unknown ones
early: [Customer.io](https://docs.customer.io/journeys/people/anonymous/events/) after 30 days,
[MoEngage](https://www.moengage.com/docs/user-guide/data/key-concepts/data-archival-retention-policy) 60 days after
the last activity.

## Decisions

- **What the Workspace knows of a person, and what it did itself, is kept at any age.** Events of a
  Contact, Outbound messages, Skipped entries, Rule Firings,
  Notify and Notice rows and Suppressions are never deleted for being old. What
  else acts on them stays as decided: an Erasure deletes or anonymises what names its Contact (ADR
  0021), a refusal of engagement tracking deletes the Contact's past opens and clicks (ADR 0120),
  and the deletion of a Workspace erases its rows once its window ends (ADR 0043). The Audit log
  keeps the Enterprise retention a Workspace sets for it (ADR 0022).
- **A Visitor with no Contact is deleted once it was last seen longer ago than the Workspace keeps one**, 13 months
  unless the Workspace sets another period, and wherever it came from, the tracker or an Event source. Its Events go with it, and so do its Bindings, which reach nobody
  ([[0179-a-web-push-binding-reaches-a-contact-only-by-proof]]). A System event that an Erasure would keep without the
  person is kept the same way here (ADR 0021). The 13 months are the year in which the Visitor can still become a
  Contact, and a month more, so that a month compares with the same one a year before. The first visit names the
  Contact's first Source
  ([[0425-the-tracker-records-the-start-of-a-visit-and-a-contact-keeps-its-first-and-last-source]]), so an earlier
  end would credit a later direct visit with what an ad did.
- **The Workspace sets the period in its settings: 1, 3, 6, 13 or 25 months.** What a company may justify differs by its
  market and by how long its customers take to decide. There is no "forever": a Visitor nobody identified has no use that
  needs it. A shorter period deletes what is past it with the next run, so the settings say how many Visitors that is
  before it is saved. A longer one brings nothing back. The Audit log records the change.
- **A Visitor is deleted whole or not at all.** Its Events go in one transaction with it, since an Identify between two
  would find a part of its history gone. One with more than 100,000 Events, which a script makes and no person, is
  left and logged: a transaction that long would hold up the others.
- **It is upkeep, not an Erasure**: nobody asked for it, so it records no `contact.erased` and sends no webhook. The
  deletions reach the Analytics store and a Warehouse feed as any other does
  ([[0432-clickhouse-answers-what-is-counted-over-many-contacts-once-it-is-connected]]), so the customer's copy and the app agree.
- **A guest's Order stays** and counts in revenue. The Visitor's Event was its only way to a Contact, so it gets none
  through that Visitor later.
- **A count is whole back to the moment the Workspace's Visitors were last deleted up to.** The Workspace keeps that
  moment, since the period alone does not tell it after a change. No Event of a Visitor is later than it was last
  seen: an Event source's time ahead of ours is read as the time of receipt, as the tracker's is (ADR 0356). A report
  that reaches further back says that Events of Visitors nobody identified are missing there.
- **Nothing else is configurable.** `SPHERICON_EVENTS_RETENTION` and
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
  query over the whole history gets an index first; what is counted over many Contacts is then read from the Analytics
  store, a ClickHouse beside Postgres ([[0432-clickhouse-answers-what-is-counted-over-many-contacts-once-it-is-connected]]).
  Postgres keeps every Event, whatever the volume.

## Considered options

- **Keep the windows, default them to forever** (rejected): two modes, one untested, and every
  report keeps its horizon.
- **Fold old rows into stored figures** (rejected): we did this and dropped it. The freeze bought one row per send at
  the price of a second reporting path and a moment after which a Broadcast's figures cannot be
  recomputed.
- **Keep Visitors nobody identified for good** (rejected): we did this and dropped it. It kept personal data that only
  the oldest counts read.
- **Strip the person from their Events instead of deleting them** (rejected): a customer's Event has free properties,
  and nothing says which of them name somebody.
- **Keep a daily count of what is deleted**, as Google Analytics and Matomo do (rejected): a second way to compute each
  report, and a Result added later could not be counted from it. It can still be added later, for the days after that.
- **A shorter period by default**, of one to six months as marketing tools have (rejected): who decides slowly would lose
  their first Source while the cookie still knows the browser, and what is deleted does not come back.
- **One period for every Workspace** (rejected): a company that promised its visitors less could not keep the promise.
- **Delete inactive Contacts on a schedule** (rejected): who is inactive differs by Workspace, so the
  Contacts of a Segment are erased by hand (ADR 0283).

## Consequences

- A Segment condition and a Trigger filter read the whole history of a Contact, and so does every report about Contacts
  and messages. The notes about a capped window leave the console and the contracts.
- A year compared with the year before it counts fewer Events in the earlier one.
- A person who comes back later starts as a new Visitor, and their first Source is that visit.

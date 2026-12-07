---
status: superseded by ADR 0215 (facts are never deleted by age); earlier in part by ADR 0101 (there is no outbox to prune: domain events are River jobs)
---

# Event retention: analytical Events expire, evidentiary Events do not

Events and the domain-event outbox grew without bound. We prune them in core with a configurable
per-instance window (default 400 days, `0` disables) that deletes only **analytical** Events;
**evidentiary** Events (consent proof, permanent bounces/complaints, unsubscribes) are kept
indefinitely as the audit and dispute record (GDPR consent proof, "why was this address
suppressed"). Suppression itself does not depend on them: it is a materialized registry that
survives Event deletion. Broadcast reports read the Outbound message's stamps (ADR 0053), not live Events, so
deleting analytical Events does not change them (the messages have a retention of their own, which
keeps their figures, ADR 0143); Complaint/Bounce rates (ADR 0011) read a short
live window far inside the retention default. The
outbox is pruned separately and more aggressively: rows strictly below the lowest consumer-group
cursor and older than a floor (7 days), since the `events` table is the durable record and
`source_id` uniqueness already dedupes redelivery. ADR 0009's "pruned" referred to metering only;
this is the actual policy.

The receipts that reject a redelivered external fact (ADR 0114) end with the same window: the
Events' own deduplication by `source_id` ends with it too, and a provider redelivers within days.
A receipt holds only a digest and no Workspace, so its age is its only end.

Orders retain their own minimal financial inputs and repeat identities for the life of the Order
(ADR 0064). That permits financial restatement after an analytical order Event or a general receipt
has expired. It adds no retention to the original customer Event, its personal data or its envelope.

Consequence: segment conditions that look back past the window are capped by it, and this is
documented as a product limit, not a bug. Deleting an Event is irreversible, so the window is an
self-hoster choice with a documented default rather than a hidden constant.

## Considered options

- **Time partitioning with drop-partition** (rejected): a unique key must include the partition
  key, which breaks `events.source_id` (the at-least-once dedupe) and the outbox primary key
  `(transaction_id, offset)`. Revisit only if `events` reaches hundreds of millions of rows.
- **Delete by age regardless of kind** (rejected): would destroy consent proof and the audit
  trail behind every Suppression and unsubscribe.
- **Documentation-only, self-hosters run `DELETE`** (rejected): unsafe against the outbox consumer
  cursors and leaves every self-hosted instance growing forever.

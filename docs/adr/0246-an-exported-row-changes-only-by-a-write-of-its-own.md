---
status: superseded in part by ADR 0260 (the Export streams, their Removals and the exported-row rules are removed)
build: [2607, 2619, 2620, 2621, 2622, 2623]
---

# An exported row changes only by a write of its own

> **Superseded in part by [[0260-export-streams-are-removed]]:** the Export streams, and with them the
> Removals and Erasures tombstones, are removed; what this ADR decides for the exported rows no longer applies.

> Amends [[0045-export-streams-are-a-pull-api-with-a-time-cursor]]: what moves a row's cursor, which
> Outbound messages the stream carries, and how a removed Event is announced.

## Context

ADR 0045's cursor `(updated_at, id)` sees a change only when the row's own write moves `updated_at`,
and it promises that a removed row is announced, never silent. Several paths break both:

- Deleting a Tag removes its `contact_tags` rows by cascade; the Contact's embedded Tag names change
  and its `updated_at` does not. ADR 0045 credits ent's `UpdateDefault` for the Tag case; in fact the
  tagging code touches the Contact explicitly, and the catalogue delete does not.
- Deleting a Template clears `outbound_messages.template_id` by `SET NULL`, unannounced, and loses the
  provenance of every Transactional message rendered from it.
- An Erasure clears a message's Contact through ent, then deleting the Contact's Enrollments clears
  its `automation_run_id` by `SET NULL`, after the cursor has passed.
- A pending message is exported once its claim commits, and a Deferral, a Hold or a stopped source
  then deletes it (`dropClaim`, `withdrawIfStopped`). The Deferral path runs on every retry of a capped
  send.
- A refusal of Engagement tracking deletes the opens and clicks of the refusing Destination's earlier
  messages (ADR 0120) with no announcement.

## Decisions

- **A foreign key never changes an exported column.** A key whose child column is a column of an
  export row, or whose child rows are embedded in one (`contact_tags`), is `ON DELETE RESTRICT`; the
  owner of the deletion writes the dependent rows through ent first, in its transaction, so each moves
  its `updated_at`. A schema test lists the exported columns and fails on any other action.
- **A Template is discarded, not deleted** (ADR 0049, as ADR 0097 does for an Integration): the
  contract still deletes it and never restores it, and a message keeps the id of the Template it was
  rendered from.
- **Deleting a Tag removes it from its Contacts.** The Tag catalogue's delete removes each
  `contact_tags` row and touches each Contact in its transaction, as removing the Tag from one Contact
  already does.
- **An Erasure clears every exported column it changes through ent**, the message's Enrollment
  included, before it deletes the rows they point to.
- **The Outbound messages stream carries a message once it has an outcome.** A pending claim is not
  exported, so the claims a Deferral, a Hold or a stopped source deletes were never seen, and the
  claim path stays off the bus.
- **A removed Event is announced by a Removal.** A **Removal** names the stream, the row's id and when
  it was removed. The reach-back of a tracking refusal publishes one per Event it deletes, in its
  transaction; an `ee/export` subscriber stores it, as the Erasure tombstone is stored, so an
  unlicensed Instance keeps nothing. A `removals` stream serves them with the same cursor. An Erasure's
  own deletions stay announced by the subject in the `erasures` stream.
- **Retention is not announced.** Audit entries pruned by their retention, the only rows of a stream
  still removed by age (ADR 0215), are not announced; the consumer's copy follows its own retention.

## Considered options

- **Removals for every deleted row, pending claims included.** Rejected: it puts a bus publish on the
  claim path for each Deferral retry, for rows a warehouse has no use for.
- **Moving `updated_at` by a trigger or a scheduled sweep.** Rejected: the database holds no logic
  (review rules, 8), and a sweep leaves a window the cursor can pass.

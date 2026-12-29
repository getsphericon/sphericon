---
status: accepted
build: done
---

# Export streams are removed

> **See also [[0417-a-warehouse-feed-writes-a-workspaces-data-into-the-customers-own-database]]:** the continuous
> feed designed again from a scenario.

> Supersedes [[0045-export-streams-are-a-pull-api-with-a-time-cursor]],
> [[0246-an-exported-row-changes-only-by-a-write-of-its-own]] and
> [[0251-an-export-stream-reads-up-to-the-oldest-running-transaction]].

## Context

The Export streams (`GET /api/export/{events,messages,contacts,erasures,audit,removals}`, the
Enterprise `export` license feature) fed a Workspace's own warehouse page by page. They cost more
than any other feature of the app for the reach they have: a `written_xid` column and an index on
four tables, a hook that stamps every write, a transaction joined around updates, two tombstone
tables (Erasures and Removals) with their consumers, and a family of timing-sensitive tests. No user
scenario needs a continuous warehouse feed yet, and the project has no users of the streams.

## Decision

The Export streams are removed, with everything that existed only for them:

- the six endpoints, the `export:read` token scope and the `export` License feature;
- the `exportstream` package and the Edition readers of the Audit entries and the Erasures;
- the Erasures and Removals tables, their writers (the `contact.erased` and `events.removed`
  consumers) and the `events.removed` bus event;
- the `written_xid` column, its indexes, the hook that stamped it and the joined transaction the hook
  opened for an update outside one;
- the exported-row rules of ADR 0246: the keys of `contact_tags` to Tags, of `events.contact_id`
  and of `outbound_messages.contact_id`, `automation_run_id` and `template_id` are back to
  `CASCADE` and `SET NULL`, a Tag is deleted without touching the Contacts that carried it, and a
  Template is deleted again, not discarded.

What is kept:

- the Erasure of a Contact (ADR 0021) is unchanged: it deletes the person's data and publishes
  the PII-free `contact.erased` event, which is still a Webhook event: the keys it carries (the
  Contact id, the Subject id, the visitors and the hashes of the address and the phone) stay, for a
  webhook receiver to delete its own copy;
- the Audit log and its CSV export stay in the Enterprise Edition (ADR 0022);
- a Workspace's data stays reachable through the CSV export of Contacts (ADR 0138), the Data export
  of one Contact (ADR 0021) and the API's reads.

A migration drops the columns and the two tables, strips `export:read` from the stored token
scopes and keeps nothing (ADR 0200). A continuous feed,
if a scenario ever needs one, is designed again from that scenario, not from these streams.

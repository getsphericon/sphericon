---
status: superseded by ADR 0260 (Export streams are removed)
build: [2607, 2624]
---

# An export stream reads up to the oldest running transaction

> **Superseded by [[0260-export-streams-are-removed]]:** the Export streams, and with them the Erasures and Removals
> tombstones and the `written_xid` column, are removed.

> Amends [[0045-export-streams-are-a-pull-api-with-a-time-cursor]]: the cursor is the writing
> transaction's id, read up to a safe horizon, and the consumer no longer overlaps its pages.

## Context

ADR 0045 orders a stream by `(updated_at, id)`, the application clock at mutation time, and takes no
lock and no position, so a row a transaction commits late can land behind a cursor already passed.
The consumer is told to re-read a trailing ten minutes and deduplicate. A row whose transaction runs
longer than the overlap (a Broadcast, an Erasure, a Workspace's large import) or a clock that drifts
further is lost without a sign, and every consumer pays for the re-read. ADR 0045 rejected a position
because a lock serializing it would throttle the Event path.

PostgreSQL gives a horizon with no lock: `pg_current_xact_id()` names the writing transaction
(`xid8`, never wrapping), and the oldest transaction still running in the database is a horizon. Every
row written by a transaction below it is committed or rolled back, so a reader that stops there never
sees a row appear behind it. The horizon is this database's: `pg_snapshot_xmin(pg_current_snapshot())`
is cluster-wide, so a long transaction in any other database on the server would stall every stream.
It is the least of the reader's snapshot xmax, the `backend_xid` of the other sessions of
`current_database()` in `pg_stat_activity`, and the snapshot's running transactions that have since
committed (invisible to the page, yet gone from the activity view). The view shows `backend_xid` of
sessions of the reader's own role, so the application connects as one role, which is how the chart and
the compose file already deploy it. Airbyte's Postgres source offers the same
incremental mode ("xmin").

## Decisions

- **A streamed row records the transaction that last wrote it.** Each table an export stream reads
  carries `written_xid` (`xid8`), set on every insert and update from the transaction's
  `pg_current_xact_id()`, which the application's transaction reads once and its ent hook stamps (ADR
  0241). The stream's index is `(workspace_id, written_xid, id)`.
- **The cursor is `(written_xid, id)`, and a page stops at the horizon.** A page reads rows after the
  cursor whose `written_xid` is below the oldest running transaction, so it never passes a row that has
  yet to commit. A long transaction delays the stream until it ends; it never loses a row. The cursor
  stays opaque in the contract.
- **No overlap.** The consumer resumes from the cursor and still keeps the latest version by id (a
  row written again comes again), but re-reads nothing. `updated_at` stays the row's time and leaves
  the cursor.

## Considered options

- **A longer overlap.** Rejected: no length is safe, and the re-read grows with it.
- **A sequence or an outbox per change.** Rejected: a sequence value is drawn before commit and has
  the same gap; an outbox adds a write per Event on the busiest path for what the horizon gives free.

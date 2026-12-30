---
build: [3547]
---

# An Analytics store answers the Event and Order tests of a Condition

> **Refined by [[0400-an-edition-is-a-module-outside-this-repository]]:** the store and its client are an
> Edition's, in a module outside this repository. The core holds the port they fill, the log of removals
> and the tables they read.

Amends [[0029-segment-rules-compile-to-generated-predicates]] and
[[0021-gdpr-erasure-and-export]].

## Context

A Segment's Condition compiles to one Postgres predicate over the Workspace's Contacts, with a
correlated count of the Contact's Events or Orders for each Event or Order test (ADR 0029). Measured on
one Workspace of 1M Contacts and 20M Events, a count with one Event test took 30 s to 7 min as
compiled. Scoping the subquery to the Workspace and stopping at N (#3539) brings it to 4–18 s, and a
preview runs up to three counts. The same Events in an embedded DuckDB answer each Event test, as the
set of Contacts that pass it, in 0.04–0.15 s (0.06–0.7 s at 50M Events), in a 177 MB file loaded from
Postgres in 1.5–2 minutes.

The heavy part is the Event history; the rest of a Condition (Tags, Custom fields, channel state,
engagement tracking, the unknown of an untracked count, the Workspace time zone) stays cheap in
Postgres once the Event tests are sets.

## Decision

- **A port in the core.** Counting a Condition, previewing it and finding a Broadcast's audience go
  through one port. The core implements it on Postgres alone, exactly, for every test: an Instance
  without the Analytics store, or whose License key lapses (ADR 0035), loses speed and nothing else.
- **The Analytics store is an Enterprise feature** (`analytics_store`), an implementation of the port.
  It holds a copy of the Events and Orders only. For each Event or Order test of a Condition it
  returns the set of Contact ids that pass it; Postgres receives the sets and evaluates the whole
  Condition with each such test read from its set. The core compiler stays the only compiler of a
  Condition's tree; the store compiles only the Event and Order tests, and both are checked against
  the same cases.
- **Postgres stays the source of truth.** Every Event stays in Postgres (ADR 0215 holds). Whether a
  Contact may be sent to is decided there, at the send, as today.
- **DuckDB, one file per Workspace, in a process of its own.** The store runs as its own process,
  built as its own image (DuckDB needs cgo; the main binary stays static), with one DuckDB instance
  that attaches Workspace files on demand and keeps the recently used ones open. Measured: an attach
  takes about 1 ms, and 500 open files of 5,000 answered a test in 1.4–1.8 ms at the median. One
  process writes the files; it holds a lease in Postgres, so two processes never write at once.
- **A projection, rebuilt at will.** Events and Orders are loaded by jobs in batches, in the order of the
  transactions that wrote them, and how far a load got (the watermark) is committed in the same DuckDB transaction as the batch. A lost or
  stale file is rebuilt from Postgres; a DuckDB release whose file format the running one cannot
  read is a rebuild too. There is no backup of its own.
- **A reader of changes stops at the oldest running transaction.** A row carries the transaction that last wrote it
  (`written_xid`, `xid8`, which never wraps), and a pass reads only rows below the oldest transaction still running in
  this database. Everything below it is committed or rolled back, so a late commit never lands behind the watermark, with
  no lock on the write path. A long transaction delays the reader and loses it nothing. The horizon is this database's:
  the cluster-wide `pg_snapshot_xmin` would let a transaction of any other database on the server stall the reader. It is
  read from `pg_stat_activity`, which shows a session's transaction only to its own role, so the application connects as
  one role. The Warehouse feed reads by the same rule (ADR 0417).
- **It answers as of its watermark.** When the store is unreachable, or more than a configured lag
  behind (15 minutes by default), or still loading after it was turned on, the port answers from
  Postgres for that call.
- **Erasure reaches it asynchronously** (amends ADR 0021). Erasing a Contact deletes its Events and
  Orders from the store in a batch job, which removes them from every answer. A DuckDB `DELETE`
  leaves the bytes in the file, so the Workspace's file is rewritten (or rebuilt) weekly, or sooner
  once deleted rows pass a threshold: the data leaves the disk within the month GDPR allows.
- **Every hard delete of a row it copies reaches it the same way.** The store follows rows by the
  `written_xid` they carry, and a deleted row has none, so a delete of an Event, an Order or an Order
  movement (a restated Order's movements, the opens and clicks a refused tracking takes back) records
  a removal of that row in the transaction of the delete, on every client of the application. The
  loader applies the removals before the rows, so an edited Order is never counted twice. A Workspace's
  final erasure records one removal instead of one for each row it deletes.
- **Passes cover every loaded Workspace together.** A pass reads the removals and the rows between the
  lowest file watermark and the horizon once for all loaded Workspaces, and applies them to each file
  in its own transaction; a Workspace with no file is loaded on its own, beside the passes, so a large
  first load holds none of the others back.
- **Observability carries no Workspace** (ADR 0018). The spec asked for a watermark age for each
  Workspace; no metric label names a Workspace, so the age exported is the least recently read
  Workspace's, and one Workspace's state and watermark are read from the store's API.

## Considered options

- **A full copy (Contacts, Tags, Custom fields as well) with the whole Condition compiled to DuckDB.**
  Faster for a whole Segment, but a second compiler of the whole tree with the same semantics, and a
  copy of tables that change all the time, where DuckDB is weakest. Revisited when a whole Segment's
  preview takes more than 3 s on a Workspace of 1M Contacts.
- **A cursor on the row's time, with a trailing overlap read again.** The Export streams did this and dropped it
  (ADR 0261): no overlap is long enough for every transaction, and the re-read grows with it.
- **A sequence, or an outbox row per change.** A sequence value is drawn before the commit and leaves the same gap; an
  outbox adds a write per Event on the busiest path.
- **ClickHouse as a separate server.** A second product to install, upgrade and size for every
  Instance that turns the feature on; the measured DuckDB answers are already under a second.
- **A search engine (Elasticsearch, OpenSearch) or a Go library (Bleve).** They filter documents;
  counting a Contact's Events in a window is not what they do well.
- **Postgres extensions (TimescaleDB, pg_duckdb, columnar).** Their licenses, unique keys or
  availability on managed Postgres rule them out for an app that runs on any Postgres.
- **Materialized Segment membership.** A Segment's membership stays never materialized: the store
  holds Events and Orders, not who is in a Segment.

## Consequences

- The Analytics store is a second process with a disk to every Instance that turns it on; the core
  needs neither.
- Two compilers of the Event and Order tests, tested on the same cases.
- A count read from the store may lag the Events by up to the configured lag; a send never does.

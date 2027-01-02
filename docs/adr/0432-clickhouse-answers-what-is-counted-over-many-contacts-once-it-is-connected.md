---
build: [4619, 4607, 4608, 4609, 4610, 4611, 4612, 4613, 4614, 4615, 4616, 4617, 4618, 4620]
---

# ClickHouse answers what is counted over many Contacts, once an Instance connects it

## Context

A Segment's Condition compiles to one Postgres predicate over the Workspace's Contacts, with a correlated count of the
Contact's Events or Orders for each Event or Order test
([[0029-segment-rules-compile-to-generated-predicates]]). Measured on one Workspace of 1M Contacts and 20M Events, a
count with one Event test takes 4–18 s, and a preview runs up to three counts. The reports count the same Events and the
Outbound messages. Facts are kept at any age ([[0215-facts-are-kept-and-a-visitor-nobody-identified-is-forgotten]]), so
both only grow.

A small Instance needs none of this: Postgres answers it at once, and a second database would be one more thing to run.

## Decisions

- **Postgres alone is the default, and every feature works on it**, at any volume. What grows is the time of an answer.
- **The Analytics store is a ClickHouse database that the operator may connect**, by one variable with its address. It
  is part of the core. It may be a server of their own or a ClickHouse service. The compose file has one, off unless its
  profile is on. The app makes the tables and loads the history by itself. A cluster of several servers that
  the operator runs is not supported yet: its tables are made in another way.
- **Postgres stays the source of truth.** Every Event, Order and Outbound message is written there and stays there. The
  store holds a copy, can be emptied at will and is then loaded again, so it needs no backup.
- **Once the history is loaded, everything counted over many Contacts is read from the store**: the Event and Order
  tests of a Condition when a Segment is counted or previewed and when an audience is found, the reports, and the
  Results. One moment switches them all, and taking the address away switches them back.
- **What concerns one Contact stays in Postgres**: the Contact's page, a Condition evaluated for one Contact in a Rule
  or an Automation, and whether a Contact may be sent to, which is decided at the send. So does the Event log. These
  read few rows by an index, and they must see what was written a moment ago.
- **A connected store that does not answer is a failure, and Postgres does not stand in for it.** A volume that needs
  the
  store is one that Postgres answers too slowly, and a fallback would put that load on the database that also
  takes Events and sends, at the worst moment. A report and a preview say that they are unavailable for now. A
  Broadcast whose audience cannot be found is Held until a Member continues or cancels it: it does not go out by
  itself hours later. An occurrence of a Broadcast series is skipped, as with an unreadable feed, and its items go
  into the
  next issue. An audience already found is sent, since the store has no more part in it.
- **What acts on people waits for the copy to catch up.** The store trails Postgres by about half a minute. A Broadcast
  and a Bulk erasure of a Segment read it only once it has everything written before they started, for 15 minutes at
  most; after that it is the failure above, and a Bulk erasure erases nobody. Reports and previews do not wait, and say
  which moment they are of.
- **Jobs of the app load the store**, in batches and in the order of the transactions that wrote the rows. There is no
  process to run beside the app, and no logical replication to set up.
- **A reader of changes stops at the oldest running transaction.** A row carries the transaction that last wrote it
  (`written_xid`, `xid8`, which never wraps), and a pass reads only rows below the oldest transaction still running in
  this database. Everything below it is committed or rolled back, so a late commit never lands behind the position of
  the
  load, with no lock on the write path. A long transaction delays the reader and loses it nothing. The horizon is this
  database's: the cluster-wide `pg_snapshot_xmin` would let a transaction of any other database on the server stall the
  reader. It is read from `pg_stat_activity`, which shows a session's transaction only to its own role, so the
  application connects as one role. A Warehouse feed reads by the same rule (ADR 0417).
- **The version of a row is its `written_xid`**, so a batch sent twice changes nothing and the newest state of a row
  wins.
  The tables are sorted by the Workspace first, and never by what can change: an Event gets its Contact later at an
  Identify and another at a Merge, and ClickHouse replaces a row only by one in the same place.
- **The Events are sorted by `(workspace_id, action, occurred_at, id)`.** Every test names one action and most a window,
  so a test reads little but its rows: one over 90 days took 0.09 s, against 0.15 s sorted by the time and 0.25–0.55 s by
  the id (1M Contacts, 20M Events, #4619). An Event's action and moment never change, and its Contact is left out because
  it does. There are no partitions: by the month, a read over all time takes 1.3 GB in place of 0.25, and some of them
  ran out of memory on a server of 2 GB.
- **The Orders and the Outbound messages are sorted by `(workspace_id, id)`, and the Movements of Orders by
  `(workspace_id, occurred_at, id)`.** What reads them goes through most of a Workspace's rows, so the order decides
  little. Sorted by the moment of the claim, the email report took 0.37 s in place of 0.22.
- **A read takes the newest version of a row with `FINAL`**, and a test of what can change (the Contact, the properties)
  is never moved before it. On 21M versions of 20M Events it costs about twice a read that ignores versions, 0.37 s and
  0.17 s over the 10M Events of the commonest action, and 0.25 GB of memory. `argMax` by the id takes 1.6 GB for the
  same answer and ran out of memory there too.
- **No column is Nullable**: an absent Contact is 0, and a moment that has not come is the epoch. A null costs a column of
  its own, and `argMax` passes over it to the Contact an Event had before.
- **The properties are kept as text**, and a filter reads them with the JSON functions, which answer every filter of the
  shared corpus as Postgres does. ClickHouse's JSON type is up to twice as fast, but it drops a null, so it cannot tell
  one from a missing key, and it keeps a list by the types of its elements, so each test of a list needs a form for
  every type.
- **The store answers a test with the Contacts that have the Events or the Orders, and Postgres takes the rest.** The
  store holds no Contacts, so for "at most" it gives those that fail the test.
- **A hard delete reaches the store through the log of removals.** A deleted row carries no `written_xid`, so its delete
  records a removal in the same transaction, on every client of the application. A Workspace's final erasure
  records one instead of one for each row. Removals are applied apart from the rows, and a row read before its removal
  does not come back after it. A removal is kept 30 days; a store that stood still for longer is loaded again.
- **Erasure reaches it asynchronously** ([[0021-gdpr-erasure-and-export]]). An erased Contact leaves every answer
  with the
  next pass, and the bytes leave the disk within the month GDPR allows.
- **Two compilers answer one Condition's Event and Order tests, checked on the same cases**, and a report is checked
  against both databases in the same way.
- **The app tells the operator early.** From 1M Events in one Workspace the Staff console and `sphericon doctor`
  recommend connecting the store. In the Staff console it can be dismissed, until a Workspace has 10M. The number is
  that
  low so that the move is made before it is urgent, while the history loads in minutes.
- **Observability carries no Workspace** (ADR 0018): the age of the copy is exported for the Instance.

## Considered options

- **An embedded DuckDB, one file for each Workspace, in a process of its own.** We did this and dropped it. An Event
  test took 0.04–0.15 s. But DuckDB had no server out of beta, so we kept one of our own: a protocol, a
  lease, files attached on demand, an image. It answered only the tests of a Condition, it ran on one machine, and
  Postgres covered its failures, so nobody noticed when it did nothing.
- **ClickHouse required for everyone.** One path of reading, but a small Instance then
  runs a second database it has no use for.
- **Move the Events out of Postgres once the store is connected.** It saves the disk, but an Event
  is written in one transaction with what it changes, and its `source_id` refuses a redelivered one
  there.
- **Fall back to Postgres when the store fails or lags.** See above. It also hides the failure from the operator.
- **Write to both databases at once.** They share no transaction, so a failure of one write leaves them different, and
  nothing shows it. A copy that trails can be measured.
- **PeerDB, or ClickPipes.** ClickHouse recommends change data capture, and for a company with its own platform team it
  is a good way. PeerDB brings a Postgres, a Temporal, an object store and workers of its own, more than the app
  itself; ClickPipes exists only in ClickHouse Cloud. A consumer that stops makes the write-ahead log fill the disk
  of the main
  database.
- **Filament, a replication library in Go.** It takes only the primary key as the order of a table, so the rows would be
  kept twice to be sorted by the Workspace. Without change data capture it reads by time and goes back five minutes,
  so a
  longer transaction is lost without a word. What it would save is the reading and inserting of a batch.
- **A cursor on the row's time, with a trailing overlap read again.** The Export streams did this and dropped it
  (ADR 0261): no overlap is long enough for every transaction, and the re-read grows with it.
- **A sequence, or an outbox row per change.** A sequence value is drawn before the commit and leaves the same gap; an
  outbox adds a write per Event on the busiest path.
- **Postgres extensions (TimescaleDB, pg_duckdb, columnar).** Their licenses, unique keys or availability on managed
  Postgres rule them out for an app that runs on any Postgres.
- **Materialized Segment membership.** A Segment's membership stays never materialized: the store holds what
  happened, not
  who is in a Segment.

## Consequences

- A count that Postgres answers from an index alone, an Event at least once or never with no filter, does not get faster:
  0.4 s on Postgres and 0.8 s with the store, half of it the copy of the ids into Postgres and the count there. A count
  that has to read the Events or the Orders does: 0.7–6.7 s on Postgres, 0.06–1.5 s with the store. With nothing in
  memory Postgres takes up to 38 s and the store about as long as before.
- A server of 2 GB counts 20M Events as fast as one of 16 GB, a few counts at a time: three at once over the whole
  history of the commonest Event passed, and of eight most were refused for memory.
- Each figure counted over many Contacts is written twice, for Postgres and for ClickHouse, and a new report is not done
  until both give the same.
- An Instance that connects the store depends on it: while it is down, no Broadcast to a Segment starts.
- The Outbound messages carry `written_xid` too, which every change of a message's state writes.
- Two figures on one screen may be of moments half a minute apart, when one is of a single Contact.

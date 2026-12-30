---
status: accepted
build: [4279, 4280, 4281, 4282, 4283, 4284, 4285]
terms: [Warehouse feed]
---

# A Warehouse feed writes a Workspace's data into the customer's own database

Answers [[0261-export-streams-are-removed]], which left a continuous feed to be designed again from a scenario.
Reverses the "pull, not push" of [[0045-export-streams-are-a-pull-api-with-a-time-cursor]]. Amends
[[0021-gdpr-erasure-and-export]] (where an Erasure reaches).

## Context

The scenario: a company already keeps the data of its product in a database for analysis, and an analyst joins it there
with the messages Sphericon sent and what people did after them, and builds reports in a BI tool. A delay of hours is
fine. A backup and an audit trail are not the purpose. ClickHouse comes first; PostgreSQL, BigQuery and others follow in
the same way.

The Export streams asked the company to write and run the reader itself: paging, deduplication, tables and deletions.
RudderStack's warehouse destinations are the model here, since they do that work for the customer: one loader with
column types of its own, and one implementation for each database. Its ClickHouse destination also shows what to avoid:
it needs a bucket between the two databases, writes a failed table again with no version on its rows, makes a table for
every event name and a column for every property, and cannot delete a person.

## Decisions

### What every database shares

- **It is an ordinary integration.** Each database is a Provider in the catalog, the feed is a Capability of its
  Connection, and whoever may manage integrations (`integrations:manage`) turns it on. PostgreSQL, a Data source
  today, gains the Capability beside what it has. Each table keeps its position, its state and its runs as an Import
  stream does ([[0350-each-subscription-and-import-stream-keeps-its-own-state-and-runs-in-the-background]]), and the
  Connection's page shows them. There is no Permission, page or statement of its own.
- **The app pushes, and names no database.** The app holds the cursor, the schedule, the retries and the state a
  Member sees. It hands the adapter tables, rows and removals in the contract's own terms: a table's name, its columns
  with types of the contract, its key, the version of each row, and the views to make over it. A new database is a
  manifest and an adapter in the `integrations` module, with no change here
  ([[0319-the-app-has-no-code-for-a-particular-provider]]). ADR 0045 rejected a push because credentials, retries and
  a warehouse schema would live in this repository: Connections have since given the first two a home, and what is
  particular to a database lives in its adapter.
- **The adapter keeps no state and owns the dialect**: its settings, the connection, the native type of each contract
  type, how tables, columns and views are made, how rows go in, and how they are replaced and deleted.
- **Every adapter keeps the same promises**, held by one suite of contract tests run against each database:
  - a batch sent again changes nothing in the end, though a database may show both copies until it merges them;
  - of two versions of a row the newer one wins, in whatever order they arrive;
  - a removal takes every version of the row away from every query;
  - the feed creates and extends its own tables and touches no other.
- **The feed marks the tables it makes and refuses a table of the same name without its mark**, or with the mark of
  another Workspace's feed. The connection check says so and asks for a database, schema or dataset of the feed's own.
  The names stay plain, with no prefix.
- **It is in the core.** One company needs it for its own reports, and it takes one repository and one release. By the
  rule of [[0014-open-core-boundary]] it stays there.
- **Rows go straight from Postgres to the database**, with no bucket between where the database allows it. Postgres
  keeps every fact ([[0215-facts-are-never-deleted-by-age]]), so a lost batch is read again. An adapter whose database
  loads only from a bucket asks for one in its own settings.
- **The interval** is chosen from 30 minutes to a day, as in RudderStack, and is 3 hours by default.
- **The connection check does the real operations** in the customer's database: it creates a table, adds a column,
  inserts a row and drops the table.

### What is written

The tables, their columns and their names are the same in every database.

- **One database (or schema, or dataset) holds one Workspace.**
- **`events` is one table for every action.** The Contact, the Broadcast, the Automation and the Channel are typed
  columns, and the other properties are one JSON column. An open or a click made by software is there, marked
  `machine`. An Event about a message a Test inbox captured is not sent. The copies of the address and the phone that
  an Event keeps for debugging are not sent either, nor what a provider or a receiving server answered in its own
  words, since it may quote the address. The kind of a bounce and the codes are sent.
- **Each System event has a view with ordinary columns**, such as `message_clicked`, generated from the System event
  catalogue. An analyst works as with a table for each event, and a BI tool that reads JSON poorly sees typed columns.
  The views leave out what software opened or clicked, so that a count agrees with the app's.
- **`contacts` holds the present state**, one row for each Contact, with Custom fields as JSON and the ids of Tags.
  The address, the phone and the name are in the clear, for the analyst joins by them. The address and the phone are in
  this table alone. A name is also in the Events that are about it, a changed field of a Contact and a submitted form,
  which would say little without it; they leave the copy with the person.
  Whether a person may be written to is not in it: that state is kept apart from the Contact, so a change of it does
  not reach the Contact's row. Unsubscribes are there as Events.
- **`orders` and `order_movements` are tables of their own.** An order Event is the customer's and is deleted by an
  Erasure, while the Order stays
  ([[0064-revenue-is-read-from-order-events-and-credited-to-the-last-clicked-message]]): revenue summed from Events
  would shrink with each Erasure and disagree with the app's.
- **Broadcasts, Automations and Tags are small tables of names**, joined by id. A name copied into an Event would be
  old after a rename.
- **No body of a sent message goes out.** An Event is copied with its properties, the text of a received message
  included.

### How a row stays right

- **The version of a row is its `written_xid`.** A pass reads the rows written after its cursor and before the oldest
  running transaction, as the Analytics store does
  ([[0347-an-analytics-store-answers-the-event-tests-of-a-condition]]). Contacts get the column too: a change of a Tag
  already updates the Contact in the same transaction.
- **Turning a feed on sends the whole history.**
- **Deletions come from the log of removals the Analytics store reads**, and are applied before the rows of the same
  pass. The log names a deleted Event by its id, so every version of it goes. An Erasure also deletes the rows that
  carry the Contact's id from every table. The anonymous Events and the Orders that survive it then arrive again
  without the person. The Contact's foreign key detaches its Orders today and stamps nothing, so Erasure detaches them
  by a write of its own.
- **A failure stops the cursor and loses nothing.** The app retries with growing pauses and says so in Needs
  attention. One failing table does not stop the others, so each table has its own cursor.
- **A feed that stood still for longer than removals are kept (30 days) starts over**, as it can no longer know what
  was deleted. It loads the whole history into new tables beside the old ones, which stay readable meanwhile, and
  swaps each when it is full.

### What is checked before it runs

- The rows are messages in the Protobuf contract. The Go types and one description of the tables are generated from
  them, and each adapter makes its DDL and its inserts from that description. An adapter that has no native type for a
  type of the contract fails the checks.
- goverter maps an ent entity to its row, so a field with no source fails the generation.
- The ent extension fails the generation when a table read by a cursor has no `written_xid`.

### ClickHouse, the first

- Rows are inserted over HTTPS. The settings are RudderStack's: host, port, database, user, password and a CA of one's
  own, with TLS on. The check refuses a server older than the oldest version supported, which is no lower than 25.3,
  the first with a production-ready `JSON` type.
- **Every table is a `ReplacingMergeTree` with the row's version, and none is partitioned**: a replaced row and its
  successor must meet in a merge. The view of `contacts` reads with `FINAL` inside, so it returns one row for a
  person.
- **`events` is sorted by `(action, toDate(occurred_at), occurred_at, id)`.** A bloom filter index on `contact_id`
  serves one person's history, since a Contact may be attached to an Event later and so cannot be in the key.

A later database settles the same points for itself in its adapter: how a row is replaced, its keys and indexes, and
its settings.

## Considered options

- **Emptying the tables to start over.** Reports are empty or partial for as long as the load takes. In ClickHouse a
  materialized view the customer built on `events` counts every row again: in a test it held 20 rows for 10. Loaded
  beside and exchanged, it kept its 10 and went on with the rows that followed.
- **Writing into a table that is already there**, as RudderStack does. The customer's own `events` would get our
  columns and rows, and an Erasure would delete from it.
- **A prefix on every table.** It makes every query longer to avoid what a schema of its own avoids.
- **Leaving `machine` to the reader in the views too**, as the platforms compared do. The count would disagree with
  the app's until the analyst learns why.
- **A contract written for ClickHouse, made general with the second database.** The app would know engines and sort
  keys, and each later adapter would work around them.
- **One small operation for each step (create a table, add a column, load), as RudderStack's interface has.** The app
  would then drive each database through its own order of steps. The app hands over the whole table and the adapter
  chooses the steps.
- **A table for each event name**, as RudderStack has. The schema then changes as the customer's events do, a property
  whose type changes needs a place for rejected values, and an Erasure visits every table. On 4M synthetic Events in
  ClickHouse, merged, a year's sum of one property read 0.17M rows from `events` in 4 ms and 0.16M rows from a table
  of its own in 2 ms.
- **The day before the action in ClickHouse's key**, as analytics products with many customers in one table have. The
  same query read 3.1M rows.
- **A pull API again.** It leaves the reader, the tables and the deletions for each customer to write.
- **Files in a bucket as the way for every database.** One more system and one more set of keys, for data Postgres
  already keeps.
- **The Enterprise Edition**, where the Export streams were.

## Consequences

- **In ClickHouse an Event may be seen twice until its versions are merged**: one sent again, or one attached to a
  Contact later. The views of Events do not read with `FINAL`, which made the same sum about twice as slow in one
  rough run on unmerged data. Counting distinct people is not affected. A sum that must be exact at once reads the
  table with `FINAL`.
- **In ClickHouse a number in `JSON` is read with `::Nullable(Float64)`.** The shorter `.:Float64` skips whole numbers
  without a word, so the guide gives the first form and an example of a view for the customer's own event.
- **Erased data leaves every query at the next pass, and the disk when the database next cleans up.** The customer's
  backups, and the tables and materialized views the customer built from these, are the customer's to clean.
- **Starting over needs room for a second copy** while it runs. A materialized view the customer built keeps working
  and lacks what the reload brought, so the guide tells the customer to build it again.
- The people who are subscribed now are not one query away; a table of that state may follow.
- A paused or failing feed delays the Erasure in the customer's copy, which the guide says.
- A column is the same in every database, so a type only one of them has is not used.
- The write hook, its column and its index are kept on Contacts for every Instance, with or without a feed.
- The speed on hundreds of millions of Events, and with more than 1,024 distinct property names, was not measured, and
  no database but ClickHouse was.
- The first version has no cluster, no window without loads, no choice of partitions and no choice of tables or
  fields.

---
status: accepted
build: none
terms: [Warehouse feed]
---

# A Warehouse feed writes a Workspace's data into the customer's own ClickHouse

Answers [[0261-export-streams-are-removed]], which left a continuous feed to be designed again from a scenario.
Reverses the "pull, not push" of [[0045-export-streams-are-a-pull-api-with-a-time-cursor]]. Amends
[[0021-gdpr-erasure-and-export]] (where an Erasure reaches).

## Context

The scenario: a company already keeps the data of its product in ClickHouse, and an analyst joins it there with the
messages Sphericon sent and what people did after them, and builds reports in a BI tool. A delay of hours is fine.
A backup and an audit trail are not the purpose.

The Export streams asked the company to write and run the reader itself: paging, deduplication, tables and deletions.
RudderStack's ClickHouse destination is the model here, since it does that work for the customer. It also shows what to
avoid: it needs an S3 bucket between the two databases, writes a failed table again with no version on its rows, makes a
table for every event name and a column for every property, and cannot delete a person.

## Decisions

### Where it runs

- **The app pushes.** The adapter in the `integrations` module holds the ClickHouse protocol, the tables and the
  inserts, and keeps no state. The app holds the cursor, the schedule, the retries and the state a Member sees. ADR 0045
  rejected a push because credentials, retries and a warehouse schema would live in this repository. Connections have
  since given the first two a home, and the third lives in the adapter
  ([[0319-the-app-has-no-code-for-a-particular-provider]]).
- **It is an ordinary integration.** ClickHouse is a Provider in the catalog, the feed is a Capability of its
  Connection, and whoever may manage integrations (`integrations:manage`) turns it on. Each table keeps its position,
  its state and its runs as an Import stream does
  ([[0350-each-subscription-and-import-stream-keeps-its-own-state-and-runs-in-the-background]]), and the Connection's
  page shows them. There is no Permission, page or statement of its own.
- **It is in the core.** One company needs it for its own reports, and it takes one repository and one release. By the
  rule of [[0014-open-core-boundary]] it stays there.
- **It inserts over HTTPS straight from Postgres**, with no bucket between. Postgres keeps every fact
  ([[0215-facts-are-never-deleted-by-age]]), so a lost batch is read again.
- **The settings are RudderStack's**: host, port, database, user, password and a CA of one's own. TLS is on. The
  interval is chosen from 30 minutes to a day and is 3 hours by default.
- **The connection check does the real operations** in the customer's database: it creates a table, adds a column,
  inserts a row and drops the table. It also refuses a server older than the oldest version supported, which is no lower
  than 25.3, the first with a production-ready `JSON` type.

### What it writes

- **One database holds one Workspace.** The feed creates and extends its own tables there and touches no other.
- **`events` is one table for every action**, sorted by `(action, toDate(occurred_at), occurred_at, id)`. The Contact,
  the Broadcast, the Automation and the Channel are typed columns, and the other properties are one `JSON` column. A
  bloom filter index on `contact_id` serves one person's history, since a Contact may be attached to an Event later and
  so cannot be in the key.
- **Each System event has a view with ordinary columns**, such as `message_clicked`, generated from the System event
  catalogue. An analyst works as with a table for each event, and a BI tool that reads `JSON` poorly sees typed columns.
- **`contacts` holds the present state**, one row for each Contact, with Custom fields as `JSON` and the ids of Tags.
  A view reads it with `FINAL` inside, so it returns one row for a person.
- **`orders` and `order_movements` are tables of their own.** An order Event is the customer's and is deleted by an
  Erasure, while the Order stays ([[0064-revenue-is-read-from-order-events-and-credited-to-the-last-clicked-message]]):
  revenue summed from Events would shrink with each Erasure and disagree with the app's.
- **Broadcasts, Automations and Tags are small tables of names**, joined by id. A name copied into an Event would be old
  after a rename.
- **No body of a sent message goes out.** An Event is copied with its properties, the text of a received message
  included.

### How a row stays right

- **Every table is a `ReplacingMergeTree` whose version is the row's `written_xid`.** Sending a batch again is safe, and
  a changed row replaces the one before. A pass reads the rows written after its cursor and before the oldest running
  transaction, as the Analytics store does ([[0347-an-analytics-store-answers-the-event-tests-of-a-condition]]).
  Contacts get the column too: a change of a Tag already updates the Contact in the same transaction.
- **No table is partitioned.** A replaced row and its successor must meet in a merge.
- **Turning a feed on sends the whole history.**
- **Deletions come from the log of removals the Analytics store reads**, and are applied before the rows of the same
  pass. The log names a deleted Event by its id, so every version of it goes. An Erasure also deletes the rows that
  carry the Contact's id from every table. The anonymous Events and the Orders that
  survive it then arrive again without the person. The Contact's foreign key detaches its Orders today and stamps
  nothing, so Erasure detaches them by a write of its own.
- **A failure stops the cursor and loses nothing.** The app retries with growing pauses and says so in Needs attention.
  One failing table does not stop the others, so each table has its own cursor.
- **A feed that stood still for longer than removals are kept (30 days) starts over**, as it can no longer know what was
  deleted: it empties its tables and sends the whole history again.

### What is checked before it runs

- The rows are messages in the Protobuf contract, and the Go types, the DDL and the insert code are generated from them.
- goverter maps an ent entity to its row, so a field with no source fails the generation.
- The ent extension fails the generation when a table read by a cursor has no `written_xid`.

## Considered options

- **A table for each event name**, as RudderStack has. The schema then changes as the customer's events do, a property
  whose type changes needs a place for rejected values, and an Erasure visits every table. On 4M synthetic Events,
  merged, a year's sum of one property read 0.17M rows from `events` in 4 ms and 0.16M rows from a table of its own in
  2 ms.
- **The day before the action in the key**, as analytics products with many customers in one table have. The same query
  read 3.1M rows.
- **A pull API again.** It leaves the reader, the tables and the deletions for each customer to write.
- **Files in S3.** One more system and one more set of keys, for data Postgres already keeps.
- **The Enterprise Edition**, where the Export streams were.

## Consequences

- **An Event may be seen twice until ClickHouse merges its versions**: one sent again, or one attached to a Contact
  later. The views of Events do not read with `FINAL`, which made the same sum about twice as slow in one rough run on
  unmerged data. Counting distinct people is not affected. A sum that must be exact at once reads the table with
  `FINAL`.
- **A number in `JSON` is read with `::Nullable(Float64)`.** The shorter `.:Float64` skips whole numbers without a word,
  so the guide gives the first form and an example of a view for the customer's own event.
- **Erased data leaves every query at the next pass, and the disk at a later merge.** The customer's backups, and the
  tables and materialized views the customer built from these, are the customer's to clean.
- A paused or failing feed delays the Erasure in the customer's copy, which the guide says.
- The write hook, its column and its index are kept on Contacts for every Instance, with or without a feed.
- The speed on hundreds of millions of Events, and with more than 1,024 distinct property names, was not measured.
- The first version has no cluster, no window without loads, no choice of partitions and no choice of tables or fields.

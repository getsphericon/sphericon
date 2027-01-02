# A Segment's Condition compiles to generated ent predicates; an Event links to its Contact by a nullable FK

A Segment's Condition is compiled into ent's generated predicates (`contact.EmailEQ`, `contact.HasTagsWith`), not
into SQL assembled from table and column names. The compiler takes the Workspace's scoped client, so a Condition can
only name what that Workspace has: a core attribute, a Tag, an Event action, or a Custom field of its catalogue
([[0006-custom-fields-not-traits]]).

- **The key of a Custom field** inside the `custom_fields` JSON column is the one name no generated predicate
  addresses. It is a bound argument, never part of the query text: a key is data from ingest (declared-by-use), so
  it can look like anything.
- **A number or a date of a Custom field is tested by a Postgres jsonpath filter in silent
  mode**, a raw fragment: ent's JSON comparisons cast the value, and one Contact's value of another
  type would fail the whole query, where the filter is false. The key, the filter and its operands
  are bound arguments. A value or a day without an offset is read in the Workspace time zone
  ([[0087-a-date-without-an-offset-is-read-in-the-workspace-time-zone]],
  [[0206-the-site-contract-takes-a-console-forms-values-as-they-are]]). Each test takes only a Custom field of its type.
- **An Event test counts the Contact's Events** of an action, at least or at most a number of times, optionally within
  the last N days and with a filter on their properties
  ([[0153-a-conditions-event-test-filters-the-events-it-counts-by-their-properties]]). It is a subquery over the Events
  linked by `contact_id`, built with ent's builder and the generated Event predicates. Where the Instance has an
  Analytics store, it answers the Event and Order tests as sets of Contacts, and Postgres evaluates the rest of the tree
  ([[0432-clickhouse-answers-what-is-counted-over-many-contacts-once-it-is-connected]]).

Reaching Events through generated code needs an edge, so `Event.contact_id` is a foreign key to Contact: nullable
(anonymous Events before Identify have none) and `ON DELETE SET NULL` (an Event outlives its Contact, so deleting
one only unlinks them).

The API carries the Condition as a typed, recursive schema: a group of tests and nested groups,
told apart by `kind`, each kind with typed fields of its own, and a tree type for each place a Condition is used
([[0181-a-conditions-shape-is-typed-by-the-place-it-is-used]]), not JSON inside a string. The
stored definition is that tree's JSON, so the contract, the stored shape and the compiler read
one format.

## Considered options

- **Keep the SQL builder behind a column-name schema.** Rejected: it is hand-built SQL with the
  names as strings, it cannot know the Workspace's catalogue, and it let a Condition's JSON key reach
  the query text (ent writes a Postgres JSON path key unescaped).
- **Keep Events FK-free and write one correlated `EXISTS` by hand.** We had Events without a foreign key and dropped
  it: it is the last hand-built piece, and the FK costs little: a primary-key lookup per insert and an indexed
  update on Contact deletion (the `(workspace_id, contact_id, action)` index covers it).

## Consequences

- An Event is written after the fact, so the Contact may be gone (erased) or not this Workspace's. It is then
  written unlinked instead of failing on the FK, which would otherwise retry the job forever.
- Erasure ([[0021-gdpr-erasure-and-export]]) deletes or anonymizes the Events explicitly before the Contact goes, so
  `SET NULL` never leaves a customer Event behind.
- A test naming a Custom field the Workspace does not have is invalid when the Segment is saved
  and when a Broadcast resolves it, instead of silently matching nobody.

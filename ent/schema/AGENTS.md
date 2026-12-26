# Database and migrations


- ORM is **ent**; schemas live in `ent/schema/*.go`, generated code in `ent/`. After a schema or
  `ent/template` edit `mise run generate:ent` regenerates `ent/` alone, in seconds; the full
  `mise run generate` is for a TypeSpec change too.
- A new `_at` field, enum named `status`, `state`, `<x>_status` or `<x>_state`, or bool declares its
  form, `Annotations(Machine())`, `Annotations(Latch())` or
  `Annotations(Attribute("<why no move depends on it>"))` (`state.go`, ADR 0109, review rule 7); the
  generation (`internal/entgen`, `mise run generate:ent`) fails without it and brings the
  `statemoment` analyzer's list (`ent/stateform.go`) up to date. A machine is named after the state
  it tracks (ADR 0243): an enum `<x>_state` (`delivery_state`), a moment `<x>_at`, never a bool; the
  generation refuses one named otherwise.
- **An entity has upsert builders only when its schema asks for them** with `entsql.WithUpsert(true)`
  in `Annotations` (an author table has them through `AuthorMixin`). `internal/entgen` turns them off
  for every other entity: they would add a large share to the compiled `ent` package, which every schema
  change rebuilds. A first `OnConflict` or `OnConflictColumns` on an entity adds the
  annotation, then `mise run generate:ent`; without it the call does not compile.
- **An entity's kind comes from its mixins.** `WorkspaceMixin` (Workspace-owned), `ArchiveMixin`,
  `DiscardMixin`, `VersionedMixin` and `RevisionMixin` each declare their kind with a marker
  (`kinds.go`), and a singleton is a whole unique index on `workspace_id` alone. `internal/entgen`
  classifies every entity by them, never by a column name, checks the schema against every rule of
  generation (each problem at once, from `mise run generate:ent`; `TestTheSchemaBreaksNoRule`) and writes
  the manifest of kinds (`ent.Kinds`). A unique index or field of an archivable or discardable entity
  is partial, or says why it holds over every row (`UniqueOverAll{Reason}`); a `workspace_id` outside
  `WorkspaceMixin` says why it does not make its entity Workspace-owned (`NotWorkspaceOwned{Reason}`).
- **A content field that a person approves is `Authored`** (ADR 0132): an entity with `Authored`
  fields has an author table, an entity with `AuthorMixin{Of: <Entity>.Type}`, `TimeMixin` and
  `WorkspaceMixin` (`broadcast_author.go`), its unique index of unapproved
  rows NULLS NOT DISTINCT (`entsql.IndexNullsNotDistinct()`); the generation refuses one without the other. The scoped client
  records the scope's Author there in the transaction of a write that creates the row or changes an
  `Authored` field (`ent/template/scoped_author.tmpl`); a lifecycle field is never `Authored`. A
  part of an object kept in rows of its own (a Versioned definition's version, a version's child
  rows) is `AuthoredThrough{Edge}` the required unique edge to the entity it belongs to, and records
  its authors in that entity's table (`automation_author.go`).
- Migrations: **ent diffs, goose applies, Squawk lints, CI guards immutability.** `mise run db:generate <desc>`
  (`tools/db`, ent's diff engine as a library, no CLI and no checksum file) diffs the ent schema against
  `migrations/` in the scratch `<PGDATABASE>_diff` database (`SPHERICON_DIFF_DATABASE_URL`) and writes a goose `.sql` file;
  `mise run db:migrate` (`sphericon migrate`) applies it with goose, the one runner of dev, tests and
  production; `tools/upgradecheck` runs Squawk over the added files; and `tools/upgradecheck immutable`
  fails a PR that rewrites a migration already on `main` unless its body has `History-Collapse:`
  (ADR 0047).
- **`migrations/` is the whole schema**: the app tables (diffed from ent) and river's tables.
  Nothing creates schema at boot: the
  server runs the same goose migrations (`internal/infra/db.Migrate`, `sphericon migrate`), and the
  tests' template databases are built by that same function, so tests run against the schema
  production gets. After an `ent/schema` edit the tests fail until `mise run db:generate` has written
  its migration.
- river's tables are river's own migrations. Versions 1 to 8 are the files `*_river_00N.sql`; every
  later version is a Go migration, a `db.RiverMigration` added to `goMigrations`
  (`internal/infra/db/gomigrations.go`), which runs river's migrator (`rivermigrate`), each river version in a transaction of its own. After a river upgrade
  `rivermigrate.Validate` in `internal/infra/db/run_test.go` tells you when one is due. Do not edit
  the river files by hand.
- **Migrations are immutable.** `tools/upgradecheck immutable` (in `check:upgrade`) fails a PR that
  modifies or deletes a goose `.sql` or Go migration already on `main`, naming each file; only a PR
  whose body has a line `History-Collapse: <reason>` may rewrite history.
- **Migration rules (ADR 0033, amended until 1.0 by ADR 0200).** Until 1.0 a migration keeps no
  data of earlier releases: it has no `DO` block that checks for stranded data, no backfill river job
  and no guard over rows an earlier release wrote; a review asks for none of them, nor for a backfill
  of those rows in the migration. A migration may still change rows, and one that does is
  tested over rows (ADR 0047). From 1.0 ADR 0033 applies in full again: between two Majors a migration
  only adds, a removal waits for a Major, a destructive migration first checks that its stranded
  data has moved, and heavy data work is a river job after the Upgrade. A long DDL is built
  concurrently without a transaction (`CREATE INDEX CONCURRENTLY` under
  `-- +goose NO TRANSACTION`). CI (`mise run check:upgrade`,
  `tools/upgradecheck`) lints the migrations a PR adds, skipping the generated river ones, and fails
  a destructive finding unless the PR title is breaking (`!`), and a blocking one (an index without
  `CONCURRENTLY`, a foreign key without `NOT VALID`, `SET NOT NULL`) under any title unless the
  statement has `-- squawk-ignore <rule>` on the line before it; a breaking PR title or commit needs
  an Upgrade note in the `BREAKING CHANGE:` footer of a commit message:
  `BREAKING CHANGE: <what broke>. Upgrade: <what to do>`. `Upgrade:` never starts a line, where
  release-please drops it, and the PR body does not count, since the repository squashes with the
  commit messages. The note is what a Self-hoster does on the Instance, and `sphericon upgrade` stops
  to show it; `Upgrade: none` when there is nothing to do. What an API client changes is told in
  `<what broke>`, and the migration and the restart of every Upgrade need no note.
- **A removal takes two releases (ADR 0368)**, so that the last release still runs on this branch's
  schema. `mise run check:schema:last-release` (CI's `test` job) compares the ent schema of the last
  release's tag with the migrated database and names what that release would miss.
  - **A column.** First release: the field becomes `Optional().Deprecated("<why>")` with no `Default` or
    `UpdateDefault`, and its uses go (staticcheck's `SA1019` names those left, which would read an empty
    value). `mise run db:generate` then only drops the `NOT NULL`. Next release: delete the field and
    generate the drop. A deprecated bool needs a `nullable-boolean` exclusion in `schemalens.yml` until then.
  - **An edge.** First release: replace the edge and its field by the plain deprecated field of the same
    column. The foreign key goes, the column stays.
  - **A table.** First release: delete the entity. The diff reads only the tables the ent schema names, so
    the table stays. Next release: write the `DROP TABLE` by hand.
  - **A rename** is a new column or table, which starts empty, and the removal of the old one.
  - **A new NOT NULL column** has a default in the database (`entsql.Default`), or starts `Optional()` and
    is tightened in the next release.
  - **A changed type or a new constraint** goes in directly only when the last release's reads and writes
    fit it; no check sees this, so say in the pull request why they do.
- The schema is plain tables: no database functions, triggers or views (`CODING_STANDARDS.md`).
- **A column of an entity in the contact export is a field of its export DTO or is named in the left-out
  list** of `TestExternalContactsExportMembersCoverEveryStoredColumn`
  (`internal/api/external/contacts_export_test.go`): a new column fails it until the contract (TypeSpec)
  carries it or the list names it.
- **A field's `Default` is only what review rule 8 allows**; any other value is set by the owner's create.
- **A reference between two Workspace-owned tables is a composite foreign key** (ADR 0017):
  `mise run db:generate` turns an edge's `x_id` key into `(workspace_id, x_id)` → parent
  `(workspace_id, id)` and gives the parent that unique key (`internal/infra/devdb/tenantkeys.go`),
  with nothing to declare in the schema. The SQL it writes still needs the hand edit every migration
  of a live table gets (the Squawk rules above, ADR 0033), in up to three files: the indexes built
  first and `CONCURRENTLY` under `-- +goose NO TRANSACTION` (Atlas may write a key before the parent's
  unique key it references), then each foreign key added `NOT VALID` in a migration that runs in a
  transaction (`check:upgrade` refuses `ADD CONSTRAINT` under `NO TRANSACTION`: the runner bounds the
  lock wait only inside a transaction), then a `NO TRANSACTION` migration that `VALIDATE`s it and
  drops the indexes it makes redundant last (`firing_owner_key*.sql`; the two-file `message_owner_keys`
  precedent is not an example: `check:upgrade` lints only the migrations a PR adds, so it never read that one).
  The index that serves such an edge leads with `workspace_id`: `index.Fields("workspace_id", "x_id")`, and a unique key over the edge column starts with
  `workspace_id` too; `check:schema` names an edge without one (`fk-without-index`).
  An index costs every write of its table, so an edge goes without one of its own, by an exclusion in
  `schemalens.yml` that says which case it is, when another index already finds the rows by the
  referenced id (a version's, for its owner key), or when the parent goes only with its Workspace,
  after these rows, and no query, of one row or of a set, reads by the edge alone. `contact_tags` is
  the one served by its primary key, which leads with `contact_id`. A plan that needs a skip scan is no reason:
  Postgres has it from 18, and the Instance runs on `postgres.MinMajor`.
  An edge to a child of another entity of the same row carries `schema.OwnerKey{Field: "owner_id"}`
  (ADR 0250, `kinds.go`): the generator adds `(workspace_id, owner_id, x_id)` → the child's
  `(workspace_id, owner_id, id)` beside the Workspace key, with the child's unique key, and an
  optional edge's key clears only its own column (`ON DELETE SET NULL (x_id)`). The hand edit of the
  migration is the same, and a violation is a fault, never caught (`internal/infra/db/ownerkeys_test.go`).
  A new pair of edges to a parent and to one of its children fails
  `TestEveryOwnerPairIsDeclaredOrListedWithItsReason` (`internal/entgen`) until the child's edge carries
  the key or the test lists the pair with its reason.
  An edge table (`Through`) between two Workspace-owned entities carries `WorkspaceMixin` too
  (`contact_tag.go`; the generation refuses a many-to-many edge without one, `m2m-through-owned`), and its rows are written through its scoped client: the many-to-many
  setters (`AddTagIDs`) cannot fill `workspace_id`.
- **The database carries no CHECK constraints, only keys and indexes**: the primary key, unique
  indexes, foreign keys and `NOT NULL`. A rule about a column's values is Go's: a closed set is an
  ent enum, and which columns each kind of row owns (a Broadcast per channel, an Outbound message
  per kind), a column derived from another (an Integration's channel from its provider), a
  normalised form (an address, a phone, a domain, a currency), a range or a JSON document's shape
  is kept by the domain module that writes the row (ADR 0107), with the Go type that writes it
  saying the same thing, so a mismatch does not compile (`outboundmessages.Ref`,
  `providers.Provider.Channel`). A schema declares no `entsql.Check` or `Checks`, and a migration
  adds no CHECK; river's tables keep their own.
- **Copy an id whose relation cannot change by its meaning** (a version's owner, an Enrollment's Automation)
  onto the rows that query by it: nothing ever has to be kept in sync, and the query needs no join.
  The copy is `Immutable()` and its field comment names what it copies. A relation that moves (which
  version is live) is a state on the row it describes, never a pointer to keep in sync.
- **A new unique index or unique field is declared by the module that owns its table** (ADR 0106):
  `db.Declare` beside the module's writes, as `docs/architecture/modules.md` describes.
  `TestEveryUniqueConstraintIsDeclaredByItsOwner` (`internal/app`) fails on an undeclared one: run it
  after `db:generate` with `mise run test -- ./internal/app -run TestEveryUniqueConstraintIsDeclaredByItsOwner`.
- `mise run db:reset` / `db:reset-test` to rebuild local DBs. A database made before the history
  collapse (the `*_init.sql` file holds the whole app schema, river's tables stay their own
  migrations) needs a `db:reset`: the guard refuses it, since its Major is older than the first of
  `db.Majors` (ADR 0033). The project is greenfield, so the next collapse is the same: one
  `History-Collapse:` line, the init diffed again by `mise run db:generate init` from the river
  files alone, the hand-written parts of the old init carried over (the storage
  parameters of `events` and `outbound_messages`, the `schema_state` row, the partial-index predicates ent's diff reads back), the owner
  keys and their unique indexes moved out of the init into migrations after it (`*_owner_key*.sql`:
  Postgres checks a row's foreign keys in the order they were made, and the Workspace key has to refuse
  first), every Go
  data migration and migration test with its fixtures removed, the next Major written to the row
  and made the only entry of `db.Majors`, and a `db:reset` for everyone.
- Test DB is separate (`SPHERICON_ENV=test`); tests get it from the migrations, see docs/agents/dev-environment.md.


Schema consistency: `mise run check:schema` runs [schemalens](https://github.com/mokevnin/schemalens)
(pinned in `.mise.toml`, which installs its ent adapter beside the CLI)
against the migrated dev database and compares it with the ent schema. Each finding carries a `fix`
for the ent schema: apply it, `mise run db:generate`, re-run. An exclusion needs a `reason` and the
user's say-so (`schemalens.yml`). CI runs it in the `test` job, not in `check`, because it needs the
migrated database. Its `enum-not-enforced` rule is off: an enum's values are checked in Go, never by
a CHECK. A new migration that adds a foreign key or an index follows the Squawk rules above:
`ADD CONSTRAINT … NOT VALID` in a migration that runs in a transaction, then `VALIDATE`, like every
`CONCURRENTLY`, under `-- +goose NO TRANSACTION`.

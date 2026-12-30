# An Upgrade only adds within a Major, and never stops a running Instance

A self-hosted Instance is upgraded by whoever runs it, often several releases late, while customer
sites keep sending events to it. So an Upgrade has to work from any release, and neither it nor a
failed one may take a running Instance down: the tracker would lose the events of that window. The
rules below make a jump safe without asking the Self-hoster to step through every release.

## Decisions

- **Releases between two Majors only add.** A new table, a nullable column, an index built
  `CONCURRENTLY`, a new field of a job or event payload. Removing or renaming any of them (a
  column, a table, a job kind, a payload field) is allowed only in a **Major**, and a column or a table is
  dropped by the release after the one that stops using it, never renamed
  ([[0368-a-removal-takes-two-releases]]). An Upgrade may skip
  any releases inside a Major; across Majors it goes through the last release of each Major it
  crosses. Until 1.0 each `0.MINOR` is a Major.
- **A destructive migration comes with a breaking commit** (`!` or `BREAKING CHANGE:`), so release-please
  cuts the Major itself, and CI runs Squawk over the new migrations and fails a
  destructive finding (the `rules` table in `internal/upgradecheck`: a dropped or renamed
  column or table, a changed column type, a NOT NULL column without a default) whose commit is not
  breaking. It also fails a **blocking** finding under any title (the same table: an index
  built or dropped without `CONCURRENTLY`, a UNIQUE or FOREIGN KEY constraint added without
  `NOT VALID`, `SET NOT NULL`, a volatile default), because a lock on a live table stops writes
  whether or not the Major changes. A statement the author has checked, such as a constraint on an
  empty table, carries `-- squawk-ignore <rule>` on the line before it. A migration is linted as
  goose runs it, in a transaction unless it says `-- +goose NO TRANSACTION`, so an index or a
  constraint on a table the same migration creates passes. Squawk's other rules are advice and never
  fail. The migration starts with a check that the data it
  strands is already moved (a `DO` block that raises), so an Upgrade that skipped a release fails
  instead of losing data. A column of derived state that is rebuilt on use, such as the send limit
  buckets, strands nothing and is dropped without the check. Job and event payloads follow the same
  rule as columns.
- **Heavy data work is a river job after the Upgrade, never a migration.** A migration is fast
  DDL; an unavoidable long one uses `CONCURRENTLY` and `-- +goose NO TRANSACTION`.
- **Until 1.0 a migration keeps no data of earlier releases**: no check for stranded data and no backfill job
  ([[0200-until-1-0-a-migration-keeps-no-data-of-earlier-releases]]). The Squawk rules and the breaking commit
  hold already.
- **Migrations are explicit by default.** `SPHERICON_DB_AUTO_MIGRATE` stays off; `sphericon migrate`
  is the one primitive, run by `sphericon upgrade`, the Helm hook, the ECS task and a command of its own under
  Docker Compose. An Instance with a `SPHERICON_DATA_DIR` has it on unless the variable says
  otherwise ([[0378-one-data-directory-and-a-database-start-an-instance]]). Switched on, a
  start migrates under a Postgres session advisory lock, so replicas take turns, for at most
  `SPHERICON_DB_MIGRATE_TIMEOUT` (default ten minutes, `0` for no limit). `sphericon migrate`
  itself has no time limit.
- **A migration never queues a table's queries behind a long transaction.** One that runs in a
  transaction waits at most two seconds for a lock (the runner sets `lock_timeout` in it); Postgres
  then rolls it back whole, and the runner retries it after a pause that doubles up to thirty
  seconds, until its time limit ends. A long transaction delays the migration, not the queries.
  A `NO TRANSACTION` migration's wait stays unbounded: Postgres cannot roll it back, so a rerun
  would start a half-applied file over, and its `CONCURRENTLY` statements wait for older
  transactions by design. It therefore holds only statements whose wait blocks no query: an index
  built, dropped or rebuilt `CONCURRENTLY`, `VALIDATE CONSTRAINT` and data changes. CI fails any
  other statement in a new one (`unbounded-lock-wait`, which a checked statement on a table no
  query reads yet escapes with `-- squawk-ignore`), so a constraint is added `NOT VALID` in a
  migration that runs in a transaction and validated in a `NO TRANSACTION` migration after it.
- **The database records its Major and a floor**, one row (`schema_state`) holding the schema's
  Major (a counter, 1 for the first, plus one per destructive migration) and the **floor**: the
  oldest release that still runs on it, which is the last release of the previous Major. Only a
  destructive migration changes it, writing both. A process refuses to start when its release is
  older than the floor (a rollback past a removal; the message names the release the database
  needs) and when the database is two or more Majors behind it (a skipped Major; it names the
  last release of the database's Major, to install first). When the database is one Major behind it
  migrates if `SPHERICON_DB_AUTO_MIGRATE` is on, otherwise refuses and names `sphericon migrate`.
  Inside a Major it does the same for migrations the database has not run: a binary's queries name
  the columns its own migrations add, so without auto-migrate it refuses and names `sphericon
  migrate` rather than start and answer with a bare 500. In development (not `SPHERICON_ENV=production`
  and not a release build) a running process also rechecks on its requests (cached for seconds) and answers `503` with a
  problem naming the command while migrations are missing, which covers a database reset under
  the dev stack; the probes pass. A development build (not `SPHERICON_ENV=production` and not a
  release, as for the development License key) does not refuse to start for migrations it could
  run either: it starts on the database as it is, answers that `503` (code `migrations_pending`)
  and the error page offers a button that runs them (`POST /ui/schema/migrations`), the way
  Rails' pending-migration page does, so a pull with new migrations needs no trip to the console.
  Production has only the start guard: a check of its own could stop a running Instance, which
  this ADR forbids, and it serves no such button.
  It does not refuse merely because the database's Major is higher: the last release of a Major
  is exactly the floor of the next, so it starts on the next Major's schema and an interrupted
  Upgrade leaves the Instance running. A release inside a Major runs on the schema of any other
  release of it once its own migrations have run, and an older release runs on a newer schema.
  A binary's table of Majors begins where its migrations do: a history collapse (ADR 0047) starts
  the next Major with the last release before it as its floor, and a database of a Major older than
  the table's first has no migration to the binary's schema, so the binary refuses it, auto-migrate
  or not, and names a new database as the remedy. Every refusal names the version, the commit and a
  link to the upgrade guide. A build with no release number (`dev`) is never older than a floor.
- **The new version migrates before it serves.** An Upgrade runs the migration with the new binary
  while the old one keeps running, and only then swaps and restarts. An interruption leaves the old
  binary on a schema it can use. A refusal or a failed migration blocks the Upgrade, never a
  running Instance. Docker Compose stops the old container before it starts the new one, so there the
  migration is a command of its own, `up` refuses while it has not run, and the state row also names the
  newest release that migrated ([[0413-compose-keeps-the-running-app-until-the-new-release-has-migrated]]).
- **Events survive the restart.** What is left is the gap of a restart on a single host, covered by
  the tracker and `/collect`: unsent events queue in the browser and retry, `/collect` takes a
  client event id and treats a repeat as a no-op, and answers `503` with `Retry-After` when the
  database is unavailable. That work has its own ticket and is a dependency of the promise.

## Considered Options

- **Upgrade one release at a time.** Rejected: a chain of Upgrades, each a restart, for whoever is
  five releases behind.
- **A "required stop" declared per release** (GitLab, Sentry). Rejected: a decision on every
  release, easy to forget, and the Major already says where stops are.
- **Self-contained migrations that move the data themselves.** Rejected: long migrations stop a
  running Instance, which is the one thing an Upgrade must not do.
- **Migrate on every start by default.** Rejected: a heavy migration under an orchestrator's
  liveness probe is the failure this ADR exists to avoid; it stays an explicit choice.

## Consequences

A destructive change waits for the next Major and is split into an add in a release and a removal
in the next Major, so a field is deprecated for a whole Major. The state row and the guard ship
before 1.0, where every `0.MINOR` is a Major, because the next release already needs them. The
destructive migration and its release must agree: it writes the new Major and the floor to the
row, and adds the same pair to `Majors` in `internal/db`, which `sphericon upgrade` also walks.

---
build: done
---

# Until 1.0 a migration keeps no data of earlier releases

[[0033-upgrades-add-within-a-major-and-never-stop-a-running-instance]] protects the data a self-hosted Instance
holds across an Upgrade: a destructive change waits for the next Major after a release that adds its
replacement, a destructive migration first checks that the data it strands has moved, and data work runs as a
river job after the Upgrade. The project is greenfield: there are no production users and no backward
compatibility to keep. Each of these protections costs a split change, a `DO` block, a job and the test that
migrates rows through them (ADR 0047), and all of it guards data that no Instance holds. So until 1.0 a
migration carries no protection for rows written by earlier releases.

## Decisions

- **A removal waits for no Major.** A job kind or a payload field is removed or renamed in the release that stops
  using it, with no add in an earlier release and no deprecation for a Major. A column or a table is dropped
  by the release after the one that stops using it and never renamed, and a new `NOT NULL` column has a default,
  so that the previous release runs on the new schema ([[0368-a-removal-takes-two-releases]]). Where the
  previous release's reads and writes fit it, a constraint or a changed type is applied over the table as it
  stands, in the form Squawk accepts (a constraint added `NOT VALID` then validated).
- **No check for stranded data.** A destructive migration does not start with a `DO` block that
  raises when the rows it strands have not moved, and a review does not ask for one, nor for a guard
  before a constraint is tightened over rows an earlier release wrote.
- **No backfill job.** Nothing carries the rows of an earlier release forward: no river job after
  the Upgrade, and no duty to backfill them in the migration either. A migration may still
  change rows when its author chooses to, and one that does is tested over rows (ADR 0047,
  review rule 12).
- **What tooling enforces stays.** Squawk's blocking rules and the `unbounded-lock-wait` check
  still fail a migration under any title (an index without `CONCURRENTLY`, a constraint without
  `NOT VALID`, `SET NOT NULL`, a volatile default, a lock wait in a `NO TRANSACTION` migration):
  they cost nothing to follow, and they are the habits 1.0 needs. A destructive migration still
  comes with a breaking commit and its `Upgrade:` line, which release-please and
  `mise run check:upgrade` read.
  The start guard of ADR 0033 (the `schema_state` row, its Major and floor) is unchanged.
- **At 1.0 the rules of ADR 0033 apply again in full**: from the first migration of 1.0 on, a
  removal waits for a Major, a destructive migration checks its stranded data first, and data work
  is a river job after the Upgrade.

## Considered options

- **Drop or rename a column in the release that stops using it.** We did this and dropped it: the previous release
  started on the new schema and its queries failed, so an Upgrade could not be undone by starting it again.

## Consequences

A database that holds rows of an earlier release may lose them in a migration, or fail one that
tightens a constraint over them; the remedy is `mise run db:reset` or a new database, as after a
history collapse (ADR 0047). The `DO` blocks already in `migrations/` stay, since a migration on
`main` is never edited.

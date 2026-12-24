---
status: accepted
build: done
---

# A removal takes two releases, so the previous release runs on the new schema

Amends [[0200-until-1-0-a-migration-keeps-no-data-of-earlier-releases]] (a column or a table is no longer
dropped or renamed in the release that stops using it) and
[[0033-upgrades-add-within-a-major-and-never-stop-a-running-instance]] (the same holds between two Majors).

## Context

An Upgrade that goes wrong should be undone by starting the previous release again, with the database left as
it is: a restored backup loses what was written since. ADR 0033 promises that the last release of a Major runs
on the next Major's schema, and the start guard lets it in. ADR 0200 made that untrue: it lets a migration drop
or rename a column in the release that stops using it. `v0.19.0` names `v0.18.0` as the oldest release that runs
on its schema, but `v0.18.0` uses a table that was renamed and four columns that are gone, and does not fill
four new NOT NULL columns. The process starts, its probes pass and its queries fail, also while an Upgrade is
rolling out and both releases run.

## Decisions

- **A column or a table is dropped by the release after the one that stops using it.** That holds now and after
  1.0, on top of what ADR 0033 asks of a Major.
- **Nothing is renamed.** A rename is a new column or table, and the removal of the old one a release later.
- **A new NOT NULL column has a default in the database.** Without one it starts nullable and is tightened a
  release later: the previous release does not fill it.
- **A type is changed, or a constraint added, in place only when the previous release's reads and writes fit
  it** (`integer` to `bigint`, a constraint its code already keeps). Otherwise a retype is a new column, and
  the constraint waits a release. No tool checks this one: Squawk names a changed type, and the review decides.
- **What ADR 0200 says of the data stays.** No backfill, no `DO` block and no guard over rows of earlier
  releases: a new column starts empty, whatever the old one held. What a release wrote is not promised to the
  one before it either, which only has to run.
- **Job kinds and payload fields stay as ADR 0200 has them.** A job the previous release does not know fails and
  is retried by river, and stops no query.
- **Three existing tools hold the removals and the new columns.** ent keeps a deprecated field's column and leaves it out of
  its queries; staticcheck names each use of such a field that is left; schemalens compares the ent schema of
  the last release with the database this branch migrates (`mise run check:schema:last-release`, in CI).

## Considered Options

- **Keep ADR 0200 and only fix forward.** Rejected: an Instance stays broken until a fix is released, and most
  releases before 1.0 carry a removal.
- **Stop the Instance, take a snapshot, migrate, start.** Rejected: events of that window are lost, and going
  back loses the writes made since.
- **A linter over the migration files** (Squawk, Atlas). Not enough: it sees that a column is dropped, not
  whether the last release still uses it, so it refuses the second release of a correct removal too.
- **Run the last release's tests on the new schema.** Rejected: the first missing table fails them all, and the
  suite runs twice.

## Consequences

A removal costs a second, small change. The database carries a column no code uses for one release. A destructive
migration still comes with a breaking commit, a new Major and its floor, and the floor is now true.

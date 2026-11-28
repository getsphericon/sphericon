---
status: accepted
---

# Ent diffs, goose applies, Squawk lints, CI guards immutability

Migrations had two runners: the Atlas CLI in development (`atlas_schema_revisions`) and goose in
the binary, the start guard and the tests (`goose_db_version`). The CLI also owned a checksum file
(`atlas.sum`) and a lint, and a database touched by one runner was unsafe for the other.

## Decisions

- **goose is the only runner.** Development, tests and production apply `migrations/` with the same
  function (`internal/db.Migrate`, `sphericon migrate`) and read the same `goose_db_version` table.
- **ent diffs, through the library.** `tools/db generate` uses ent's versioned-migration engine (the
  Atlas Go library, kept in `go.mod`) against a scratch diff database and writes a goose file. It
  needs no CLI and no checksum file: the file is hidden from the library in memory.
- **Squawk lints.** `tools/upgradecheck` runs Squawk over the migrations a PR adds (ADR 0033).
- **CI guards immutability.** `tools/upgradecheck immutable` fails a PR that modifies or deletes a
  migration already on `main`, replacing the checksum's job; only a PR body line
  `History-Collapse: <reason>` may rewrite history.
- **A migration that touches rows is tested over rows.** One that reads or rewrites rows (an
  `UPDATE`, `INSERT` or `DELETE`, a `DO` block that raises, a Go migration, a `VALIDATE` over rows a
  backfill fixed) comes with a test that migrates a database of its own up to the migration before
  it, loads rows in that schema's shape, migrates and reads the result. A migration of DDL alone
  needs none, and none is run twice: goose records each version and never applies it again. The
  rule holds from 2026-11-12 on; migrations already on `main` are not tested after the fact. A
  history collapse removes such a migration with its test and fixtures: on a fresh database it
  has no rows to move.
- The Atlas CLI, `atlas.hcl` and `migrations/atlas.sum` are removed. A developer with an older
  dev database runs `mise run db:reset` once.

## Consequences

- One tool less in the toolchain and one migration table to reason about.
- Editing an applied migration is caught by a CI failure, not by a hash mismatch at `migrate` time.

---
status: accepted
build: done
---

# One data directory and a database start an Instance

Amends [[0376-an-instance-can-make-its-own-keys]] and
[[0172-the-configuration-is-the-process-environment-read-by-one-library]].

## Context

The release binary runs without Docker, but a first start took five settings: the database, two keys, the storage
of uploaded pictures and the migrations at start. Without the last two an Instance refused to start until
`sphericon migrate` had run, and had uploads turned off. Only the address of the database is a thing the program
cannot know.

## Decisions

- **`SPHERICON_DATA_DIR` replaces `SPHERICON_KEYS_DIR`**, which no release carried. The keys are in `keys/` inside it, and
  the uploaded pictures in `uploads/`. The directory is made when it does not exist.
- **It completes variables, and never overrides one.** Where they are empty, it stands in for the two keys,
  `SPHERICON_BLOB_URL` and `SPHERICON_DB_AUTO_MIGRATE`. Every other part of the program reads those as before and
  does not know of the directory.
- **It turns the migrations at start on.** A directory on one machine means one replica, and one replica
  needs no separate step. The guard of the schema still refuses a binary the database cannot run.
- **It is off by default.** A container or a cluster without a volume would lose the directory at the next start, so
  the program never picks one by itself.

## Considered and left out

- **A PostgreSQL inside the program.** Its major upgrades, its backups and its recovery would become the program's
  own work, on a server where the Self-hoster has tools for them.
- **SQLite.** The job queue, the event bus and the reports are written for PostgreSQL.
- **Command line flags.** The process environment stays the one place of the settings (ADR 0172).

---
status: accepted
build: done
---

# A Linux package carries the service, and the program stays one binary

Builds on [[0378-one-data-directory-and-a-database-start-an-instance]] and
[[0034-sphericon-upgrade-and-a-parseable-version]].

## Context

On a server without Docker a Self-hoster unpacked the binary, made a user, a file of settings and a systemd unit
copied from the guide. Each was a place for a mistake, and none was a choice.

## Decisions

- **Each release has a `.deb` and an `.rpm`**, for amd64 and arm64, built by GoReleaser and listed in the signed checksums.
  Their names carry no version, so the address under `releases/latest` stays the same.
- **The package holds the binary, the unit, a system user and `/etc/sphericon/env`.** The data directory is
  `/var/lib/sphericon`, which systemd makes for the user of the service.
- **The settings start with a PostgreSQL on the same server, over its local socket.** The system user is the database
  user, so there is no password. PostgreSQL is recommended, not required: the database may be elsewhere.
- **An install does not start the service**, because the database has to be there first. An upgrade restarts it when it
  runs, and the migrations run at that start.
- **An upgrade keeps the settings; a removal keeps the data and the user.** The keys in the data directory
  open the secrets in the database.

## Considered and left out

- **A package repository for apt and dnf.** It needs hosting and a signing key of its own. An install from a
  downloaded file comes first.
- **A script that is piped into a shell.** It would do what a package does, without its upgrade and its removal.
- **`DynamicUser=`.** PostgreSQL would have to know a user that exists only while the service runs.

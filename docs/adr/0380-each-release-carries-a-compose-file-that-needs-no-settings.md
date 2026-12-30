---
build: done
---

# Each release carries a Compose file that needs no settings

Builds on [[0376-an-instance-can-make-its-own-keys]],
[[0378-one-data-directory-and-a-database-start-an-instance]] and
[[0033-upgrades-add-within-a-major-and-never-stop-a-running-instance]].

## Context

A first start with Docker Compose took two downloads and four values, three of them random strings the
Self-hoster made by hand. HTTPS was a program of their own choosing. The file was downloaded from `main` and ran the
`latest` image, so it could name a variable the released image did not know, and a `pull` could upgrade an
Instance by accident.

## Decisions

- **`compose.yaml` is attached to each release, with the version of that release inside.** release-please writes the
  version, GoReleaser attaches the file and lists it in the signed checksums. The guide downloads it from
  `releases/latest`. `SPHERICON_VERSION` still wins, for a test of another image.
- **`docker compose up -d` works with nothing set.** The Instance makes its keys on a volume of its own, and
  serves `http://localhost:3000` on the loopback address.
- **The settings live in an optional `.env`, which is handed to the app whole.** Nobody edits `compose.yaml`, so an
  upgrade replaces it by the next release's.
- **An Upgrade is `docker compose run --rm migrate && docker compose up -d`**; a first start stays one command
  ([[0413-compose-keeps-the-running-app-until-the-new-release-has-migrated]]).
- **The database password has a default.** The database publishes no port; whoever can reach it on the
  Compose network can already read the password from a container beside it. `POSTGRES_PASSWORD` still sets another.
- **HTTPS is a profile.** `COMPOSE_PROFILES=https` starts Caddy for the address in `SPHERICON_APP_URL`, by its one-line
  `reverse-proxy` command. It is off by default: a local try needs none, and many servers have a proxy already.
- **An installation made before this keeps working**: the keys, the password and the version in its `.env` win over
  every default here.

## Considered and left out

- **An install script.** It would hide two commands behind a program that has to be trusted and maintained.
- **Caddy always on.** It takes ports 80 and 443, which a server with a proxy does not have free.
- **A Caddyfile.** It is a second file to download for what one command says. A Self-hoster who serves
  Tracking domains needs on-demand certificates and runs a proxy of their own.

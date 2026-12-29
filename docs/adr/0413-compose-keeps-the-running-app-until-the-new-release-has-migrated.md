---
status: accepted
build: done
---

# Compose keeps the running app until the new release has migrated

> Amends [[0033-upgrades-add-within-a-major-and-never-stop-a-running-instance]] (how the rule is kept under Docker
> Compose, and what the state row holds) and [[0380-each-release-carries-a-compose-file-that-needs-no-settings]]
> (an Upgrade is two commands, a first start stays one).

## Context

ADR 0033 says that a failed migration blocks the Upgrade, never a running Instance. Under `docker compose up` that was
not true. Compose stops and removes the old container while it creates the new ones, and only then waits for
`depends_on`: `service_completed_successfully` holds back the start of the new app, not the stop of the old one. A
migration that failed, or one that `migrate` refused because a Major was skipped, left the Instance down.

No setting of the file makes one `up` migrate first. `pre_start` runs after the old container is gone, and
`update_config` works in Swarm only. A `pre_stop` hook that fails is what stops `up` before it replaces a
container, and the old one runs on.

## Decisions

- **An Upgrade with Compose is `docker compose run --rm migrate && docker compose up -d`.** The new release migrates
  beside the running app, as the Helm hook and `sphericon upgrade` do.
- **`up` alone refuses.** The `pre_stop` hook of the app runs `sphericon migrate --require <release>` in the running
  container, with the release of the new file. It fails while that release has not migrated the database, and names the
  command to run.
- **The state row records the newest release whose `migrate` ran to its end** (`migrated_by`), also when it had nothing
  to apply. An older release that migrates again changes nothing there, so the previous `compose.yaml` can be put back.
- **The check passes when there is nothing to compare**: an image tag that is not a release, or a database that does not
  answer. Compose may have stopped the database for the same Upgrade, and a refusal would then leave both down.

## Considered options

- **The two commands alone.** Rejected: `docker compose up -d` still looks right, and still takes the Instance down.
- **The number of the newest migration in the file**, in place of the release. Rejected: every migration would change
  `compose.yaml`, and one merged late, with an older number, would pass unseen. release-please already writes the
  release there.
- **A hook that migrates by itself.** Rejected: it runs in the old container, which has no new migrations, and on
  `docker compose down` too.
- **The app migrates on start.** Rejected: the old container is already gone by then.
- **A provider service or a second copy of the app behind a proxy.** Rejected: each asks the Self-hoster to install or
  run something more (ADR 0380).

## Consequences

- Between a new `compose.yaml` and its migration, `docker compose stop` and `down` refuse as well.
- A release that also changes the `postgres` service is not protected from `up` alone: Compose replaces the database
  first, and the check finds none.
- The old app serves on the new schema until `up` replaces it, which ADR 0368 makes safe for the last release before a Major.

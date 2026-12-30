---
status: accepted
build: [4333]
---

# An integration that sends is renamed to Sender everywhere at once, the database included

Builds on [[0422-every-outside-service-that-does-not-send-is-an-integration]], which gave the word Integration to the
outside service and left this rename for later. Makes one exception to [[0368-a-removal-takes-two-releases]]. Amends
[[0061-access-to-an-operation-is-declared-in-the-contract]] (the Permission and the scopes of Senders).

## Context

The console and the glossary say Sender. The contracts, the code and the database still say `integration` for it, the
word that now means a store or a CRM: in the paths and fields of `/api` and `/ui`, the MCP tools and the SDKs, in the
table `integrations` and three more, in columns of 13 tables, in the steps of published Automations, the properties of
Events, the actions of the Audit log and the scopes of tokens.

ADR 0368 renames nothing: a new table starts empty and the old one goes a release later. For this rename that means a
Workspace with no Sender. Keeping the old names in the database for good would leave two words for one thing in every
query. The project is greenfield, so neither price has to be paid.

## Decisions

- **One word everywhere, in one release, with no alias**: `/senders/{senderId}`, `senderId`, the MCP tools, the ent
  entity `Sender`, the tables `senders` and `sender_*`, the columns `sender_id`.
- **The tables, columns, indexes and constraints are renamed in place** (`ALTER … RENAME`), which keeps their rows.
- **This is an exception to ADR 0368, for this rename alone.** The release before does not run on the new schema: the
  migration starts a new Major and puts the floor at its own release. The way back is a backup.
  `check:schema:last-release` has nothing to compare when the last release is below the floor, and says so.
- **The instance is stopped for the migration.** The `Upgrade:` line says: back up, stop, migrate, start.
- **What the app reads again is rewritten in the migration**: the key in the steps of Automation versions, and the
  actions in the Audit log. Both have a test over rows.
- **Events are not rewritten.** New ones have `senderId`, and an earlier one keeps `integrationId`, which a Condition on
  `senderId` does not find ([[0200-until-1-0-a-migration-keeps-no-data-of-earlier-releases]]).
- **Senders get a Permission and scopes of their own**: `senders:manage`, `senders:read` and `senders:write`.
  `integrations:*` keeps the Connections, a Warehouse feed and the imports. An Owner and an Admin have both.
- **A Connection stays under `integrations:*`, also one that sends**: it is one account for all its uses. Setting up a
  new account to send through takes both.
- **No token is given the new scopes.** One that manages Senders is issued again, and an agent asks for access again.

## Considered options

- **Keep the names in the database and map them in ent.** No stop and no exception, but the old word stays in every
  table, stored key and Audit log action, and a customer meets it in both.
- **Two releases by ADR 0368, with a copy of the rows.** It needs an exception too, for the copy, and two sets of
  tables written for a release.
- **One Permission for both.** `integrations:manage` would go on governing Senders.

## Consequences

An upgrade to this release stops the instance for the length of its migration, and cannot be undone by starting the
release before.

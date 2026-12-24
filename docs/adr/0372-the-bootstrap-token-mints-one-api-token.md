---
status: accepted
build: done
---

# The bootstrap token mints one API token and is then spent

Amends [[0022-audit-log-ee-captured-at-scoped-client]]: the bootstrap token's mint is no longer left out
of the Audit log.

## Context

`SPHERICON_BOOTSTRAP_TOKEN` lets a deployment get its first API token with no User signed in. The
contract calls it one-time. A value that mints on every call is a permanent credential for as long
as it stays configured, and whoever set it has to remember to unset it.

## Decisions

- **The first call that mints spends the bootstrap**, in the transaction that mints. Two calls at once
  mint one token. A call refused for its input spends nothing.
- **The record is the Instance's** (`bootstrap_spend`, one row): it outlives the minted token, its
  revocation and the Workspace, and nothing clears it. A new first token is created in the console by
  an Owner or Admin. The row's presence is the fact, taken by `ON CONFLICT DO NOTHING` (review rule 8):
  there is no earlier row whose moment a latch could be set on.
- **Only the right token learns that the bootstrap is spent** (409, `bootstrap_token_spent`). A wrong
  token gets the same 401 before and after.
- **The mint is an Audit entry of its own**, `api_token.bootstrap`, by the system: no login made it.

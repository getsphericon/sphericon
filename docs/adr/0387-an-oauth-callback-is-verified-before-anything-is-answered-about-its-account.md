---
status: accepted
build: done
---

# An OAuth callback is verified before anything is answered about its account

> **Amended by [[0402-an-ad-audience-holds-the-people-of-a-segment-version]]:** a Provider that signs no callback
> says so in its manifest, and its account is proved by the exchange before anything is answered about it.

Builds on [[0292-a-connection-can-serve-several-sending-integrations]].

## Context

One account that a Member authorizes through OAuth holds one Connection across the Instance, and every Workspace
authorizes with the Instance's one application at the Provider. A new grant can retire the tokens issued earlier for
the same account and application, so a second Workspace has to be refused before its code is exchanged. That refusal
says something about the account, so it is owed only to someone who has just authorized the application there.

## Decisions

- **Completing an authorization goes: verify the callback, look for a conflict, exchange the code.** The Provider's
  adapter verifies the callback's signature, state, account and signed freshness fields without calling the Provider
  and without returning a token (`OAuth`, `verify_callback`). The conflict is found by the unique index, on a
  transaction that is rolled back. The exchange checks the callback again.
- **A callback that does not verify gets the refusal of an invalid callback**, whether or not the account is connected
  somewhere. A renewal of a Connection's authorization is verified the same way, before anything is judged of it.
- **A verified callback keeps the specific refusal of a taken account**, so the person who holds the account learns why
  it cannot be connected. It does not name the Workspace that has it.
- **A conflict revokes nothing.** A revocation can end the application's whole authorization at the account, the other
  Workspace's included.
- **A Provider that signs no callback cannot connect a new account this way.** Its adapter answers `UNSUPPORTED`, and
  the app refuses the callback. No bundled Provider is one. Adding one takes a decision of its own about what it may
  be told of a taken account.

## Consequences

- An external executor has to implement `verify_callback`: one that does not answers `UNSUPPORTED`, and no account
  can be authorized through it until it is upgraded.

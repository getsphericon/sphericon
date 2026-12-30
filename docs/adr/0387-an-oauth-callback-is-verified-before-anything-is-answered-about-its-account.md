---
build: done
---

# An OAuth callback is verified before anything is answered about its account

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
- **A Provider that signs no callback says so in its manifest, and the exchange proves its account.** The state still
  ties the callback to the Member and the attempt. The adapter exchanges the code, asks the Provider whose tokens
  they are and refuses those of any account but the one the Member named. Only then does the app look for a
  conflict, so what it says of a taken account is said to someone who holds the account. This is safe because
  such a Provider's new grant leaves the earlier ones working, which the manifest asserts too
  ([[0402-an-ad-audience-holds-the-people-of-a-segment-version]]).

## Consequences

- An external executor has to implement `verify_callback`, unless its manifest says that the Provider signs no
  callback: one that does neither answers `UNSUPPORTED`, and no account
  can be authorized through it until it is upgraded.

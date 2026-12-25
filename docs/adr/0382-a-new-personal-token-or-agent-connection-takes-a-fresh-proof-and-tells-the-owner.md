---
status: accepted
build: done
---

# A new Personal token or Agent connection takes a proof of identity and tells the owner

Amends [[0052-a-passkey-replaces-the-password-and-the-second-factor]],
[[0170-the-first-proof-of-an-address-drops-what-was-set-up-before-it]] and
[[0198-account-notices-for-email-and-password-changes]].

A Personal token and an Agent connection act as the User outside the console, and both outlive the
session that made them: a password change, a password reset and signing out everywhere end
sessions and leave them working. Making one is therefore a step of the same weight as adding a way
to sign in.

## Decisions

- **Minting a Personal token and approving an Agent connection take the proof of adding a Passkey**
  (ADR 0052): the password, or for a User with none a fresh provider login or Passkey check. There
  is no second mechanism. The proof must still hold against the User's row, locked, in the
  transaction that stores the token or the authorization code. Denying a connection asks for none.
  After a provider sign-in the User lands back on the screen they left, the consent screen with its
  request.
- **The owner is mailed** when a Personal token is minted and when an Agent connection is made (the
  client exchanges its code; a refresh makes none): the name, the Workspace, the time and the page
  that revokes it, never the secret.
- **A password change, a reset and signing out everywhere revoke neither**, so that a routine
  change does not stop a User's scripts. The mail about a changed password, which a reset sends
  too, says that they stay and links to the pages that list them, only when the User holds any.
- **One action revokes all of them**: every Personal token and Agent connection of the User in
  every Workspace, with the codes not yet exchanged, offered on each page that lists them. Each is
  recorded as a single revocation is. It asks for no proof: it only takes access away.
- **The mint form preselects a lifetime of 365 days**; a token that never expires stays a choice.

An absolute lifetime of an Agent connection is not decided here.

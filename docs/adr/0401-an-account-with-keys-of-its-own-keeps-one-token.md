---
status: accepted
build: done
---

# An account with keys of its own keeps one token

Amends [[0336-data-sources-receive-events-independently-of-imports]] (how an account is authorized).

## Context

An OAuth account was one a Member authorizes on the Provider's site, through an app the operator
registered there. Some services have no such app for a customer to authorize. They give the account a
client ID and a secret, and issue a token for them that works for a day.

Such a service may limit the tokens an account has at once, sometimes to a handful, and count those of
every program that uses the same keys. An app that asks for a token whenever it needs one uses them up
within hours.

## Decision

- **The keys are the settings of the account**, entered, sealed and replaced as those of any account
  with an account schema. The operator registers nothing, and the console has no flow of its own for it.
- **The keys go only to the operation that brings a token.** Every other operation of the adapter gets
  the token. The one exception is a migration of the settings to another version, which rewrites them all.
- **A Connection has one token**, kept in its system state and refreshed when it is about to expire. The
  keys bring another only when the Provider refuses the refresh, or gave no refresh token. A Provider
  that cannot be asked has refused nothing, and is asked again later.
- **A token the Provider refuses before it expires is replaced, once an hour at most.** Its owner may have
  ended every token of the account to make room, as the next rule asks of them. The hour keeps an account
  whose every token is refused from reaching the limit.
- **The app never revokes a token by itself.** At the limit it says so, and the Member removes the ones
  nobody uses, or waits until they expire. A service may only be able to revoke all of them, which would stop the customer's other
  programs.
- **New keys are checked with a token of theirs, and that token is saved with them.** Keys that an edit
  leaves as they are keep the token they have. A token whose check then fails is lost, and ends by itself.
- **Such an account imports and keeps Ad audiences** ([[0402-an-ad-audience-holds-the-people-of-a-segment-version]]).
  Sending, subscription topics, received events and settings with options of the account would each need to
  replace a refused token too, and no Provider asks for it yet. One that declares them beside such a grant is
  shown as unsupported.

## Considered options

- **Ask for a token at each import.** It needs nothing stored, and reaches the limit on the first day.
- **Keep the keys in the adapter's reach and let it hold the token.** An adapter keeps no state
  (ADR 0336), and several copies of the app would each hold a token.
- **Revoke every token at the limit and start over.** It repairs the Connection at the cost of whatever
  else the customer runs with the same keys.

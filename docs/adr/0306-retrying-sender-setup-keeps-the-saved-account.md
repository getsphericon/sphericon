---
build: [3122, 3138, 3139, 3140, 3141, 3142, 3143]
---

# An unconfirmed change at the Provider is checked before it is made again

A Connection authorizes the account. A Sending integration uses that authorization for one Channel (ADR 0292).
Setting up a sender may also change something at the Provider, such as where its webhook points. When the answer to
that change is lost, the app cannot tell whether the change was made, and repeating it blind can discard incoming
updates.

## The account and its first sender are saved together

One request creates the Connection and its first sender ([[0298-the-first-real-send-completes-setup]]). A refusal
returns the form's field errors and saves nothing, so an account is never saved without its first sender and there
is no setup to resume. An unanswered check of credentials follows ADR 0298.

## Check an unconfirmed change at the Provider

When the Provider exposes enough information, the server automatically checks whether
the intended change took effect. A confirmed change lets setup continue without applying
it again. If the result cannot be established, keep it unconfirmed and offer an explicit
repair action on the saved account. Nothing makes the change again by itself, and no time that passes resolves an
unknown result. How the check and the repair work is in
[[0308-callback-setup-reads-before-it-writes-and-never-takes-a-sender-another-route-holds]].

## Considered options

- **Saving the account first and its sender after it**, with a typed result that says which of the two was saved,
  and an outcome of each submission kept for 24 hours under an ID in the browser's tab, so that a lost reply could
  be recovered. We did this and dropped it: one request that saves both or nothing leaves nothing to recover.

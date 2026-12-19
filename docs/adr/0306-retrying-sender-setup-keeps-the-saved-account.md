---
status: accepted
build: [3122, 3138, 3139, 3140, 3141, 3142, 3143]
---

# Retrying sender setup keeps the saved account

> **Amended by [[0319-the-app-has-no-code-for-a-particular-provider]]:** the Connection and its first sender are created together in one request, so
> an account is never saved without its first sender. The typed result with `senderRequired`, the
> account kept for a retry and the stored outcome of a submission with its session ID are gone: a
> refusal returns field errors and saves nothing. A change at the Provider whose result is
> unknown, and its check, stay as written for the webhook of a Provider (ADR 0308).

A Connection authorizes the account. A Sending integration uses that authorization
for one Channel (ADR 0292). A person can enter both in one form and lose the reply
after either save. Two accounts can have the same name. Listing them cannot establish
which one this submission created.

## One submission can have several outcomes

When the first sender is known, one `/site` operation accepts the account and sender
fields together (ADR 0305). The server supplies the Connection ID. Validate the request
shape before starting. A refusal before saving the account returns the form's field
errors. Once the account is saved, return a typed result:

- `connected` carries both IDs. Delivery readiness is still checked separately.
- `senderRequired` carries the Connection ID and field errors for a definite sender
  refusal. Correcting the sender starts a new submission on the saved account.
- `unconfirmed` carries the Connection ID when a change at the Provider may have taken
  effect. Check the remote result before attempting that change again.

A Provider that lists available numbers only after authorization requires a choice
between saves. Save the account and open its new-sender page. An unanswered check of
credentials still follows ADR 0299. An uncertain change to a webhook has a different
consequence because repeating it can discard incoming updates.

## Recover the result of the same submission

Begin with sender setup. Give a submission an identity that survives a lost reply.
Scope it to the Workspace, caller and operation. Recheck Permissions on recovery.
Guarantee idempotency for 24 hours from the server's first claim of that identity,
following the window used by the external API (ADR 0222). During that window a retry
with the same input returns the recorded outcome or continues from the last confirmed
step. Reject changed input under the same identity. Concurrent attempts must agree on
a single owner of each local write. After the window closes, the console directs the
person to check saved accounts and senders before starting a new submission.

Before submitting, the console keeps only the opaque submission ID in the tab with
Mantine's `useSessionStorage`. After a reload in that tab, use the generated TanStack
Query options to read the outcome from `/site` by ID. The ID grants no access on its
own. Reloading never resubmits the form. Keep form values and the mutation cache out
of browser storage because the mutation variables can contain credentials.

Record each local result in the transaction that creates it. A crash after saving the
Connection must leave its ID recoverable. The sender and its result have the same
requirement. Caching the HTTP response after either commit leaves a gap. Keep credentials
and raw Provider replies out of the retry record.

This qualifies ADR 0299's rule on stored state. The saved resources still determine
what remains to set up. Only the outcome of a particular submission needs a separate
record. That extra persistence buys safe local retries. A local commit cannot establish
whether a remote Provider applied a change whose answer was lost.

## Check an unconfirmed change at the Provider

When the Provider exposes enough information, the server automatically checks whether
the intended change took effect. A confirmed change lets setup continue without applying
it again. If the result cannot be established, keep it unconfirmed and offer an explicit
repair action on the saved account. Expiry of the 24-hour retry window never triggers
another attempt or resolves an unknown result.

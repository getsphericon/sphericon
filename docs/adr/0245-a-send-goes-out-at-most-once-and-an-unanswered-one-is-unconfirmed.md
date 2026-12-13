---
status: accepted
build: [2606, 2612, 2613, 2614, 2615, 2616, 2617, 2618]
terms: [Unconfirmed]
---

# A send goes out at most once, and an unanswered one is Unconfirmed

> Amends [[0222-the-external-api-follows-http-standards-then-stripes-practice]] (how an
> `Idempotency-Key` is settled and what it replays) and [[0015-outbound-send-single-chokepoint]] (what
> a claim holds and what a retry may do).

## Context

The Outbound message promises that a retry never sends twice. Three paths break it today:

- A Transactional send keys its message with a fresh ULID on every call
  (`"transactional:auto:" + ulid`), so a client that retries with the same `Idempotency-Key` after a
  lost answer reaches the provider again.
- The `Idempotency-Key` row is settled by Workspace, token and key alone. An attempt that outlived its
  one-minute lease can write its answer onto, or delete, the row of the attempt that took it over.
- A claim whose provider call timed out is released and resent at once, and a claim whose worker died
  is taken over after its lease and resent. Neither knows whether the provider took the message.

None of the providers (SES, SMTP, Twilio, Telegram) takes a deduplication token, so a lost answer
cannot be checked with the provider or made safe to repeat. One of the two must give: the promise
not to send twice, or the certainty that every message was sent. Klaviyo, Customer.io and Braze keep
no idempotency on their send APIs at all; Stripe, whose practice ADR 0222 follows, replays a key's
recorded outcome and never runs the effect twice.

`claimed_at` meanwhile is the lease's start, the fence of every write, the mark of a released claim
(set to the Unix epoch), the time Live usage counts an in-flight send by, the Message's public
`createdAt` and a column of the export, so a takeover moves the public time and a released claim
falls out of every Usage figure.

## Decisions

- **At most once.** Immediately before the provider call the attempt records that it hands the
  message over. A definite refusal clears the mark and the claim may be retried as today. An answer
  that does not say whether the provider took the message (a timeout or a broken connection after the
  request was written), or a lease that ran out on a marked claim, ends the message **Unconfirmed**:
  final, never resent. A claim whose lease ran out without the mark is taken over and sent, since
  nothing reached the provider. `Sender.classify` gains the ambiguous class; every adapter says which
  of its errors are ambiguous.
- **Unconfirmed counts as possibly sent.** It counts against the Send cap, the Provider limit and the
  Frequency cap, as a sent message does, so an unanswered message never makes room for another. It is
  not in Usage's `emails_sent`, which counts only what a provider accepted (ADR 0248). Reports and the
  API show it as its own delivery state, and an Automation goes on to its next Step as after a sent
  one. A delivery report can never reach it, since it has no provider message id.
- **A switch over the delivery state has no default.** `exhaustive` already runs; a switch over
  `delivery_state` lists every member, so the next state added fails the build where it is not handled
  (`DeliveryState` falls through to sent today).
- **The SMTP `Message-ID` is the Outbound message's.** It is derived from the message's id, not drawn
  per attempt, so a mailbox provider that sees the same message twice can tell.
- **A Transactional retry finds the same message.** The `Idempotency-Key` row is the operation: a
  takeover after its lease keeps the row and raises its generation, and only the attempt holding the
  current generation completes or abandons it. The Outbound message is keyed by that row's id
  (`transactional:<row id>`), not by the client's key, which ADR 0215 keeps out of the message. A
  retry then answers with the recorded outcome, or with the message's current state when the answer
  was lost after the send; a retry that meets a live claim is answered `409`. A request without the
  header keeps its fresh key.
- **A Hold is not replayed.** Like a `429`, a held send's answer frees the key: a Hold is reversible,
  and a retry after it lifts sends.
- **`claimed_at` is when the message was first claimed, and never moves.** It is the Message's
  `createdAt`. The right to finish the send is a separate attempt number, the fence of every write, and
  a lease end, cleared on release; a takeover raises the attempt and sets a new lease end.
- **In flight is every pending message.** Live usage counts every pending email Outbound message of
  the Workspace, released ones included, until its outcome is recorded.

## Considered options

- **At least once, with the promise softened.** Rejected: a duplicate receipt, OTP or campaign email
  is the failure a customer notices and cannot undo; an Unconfirmed message is visible and the client
  of a Transactional send can retry it with a new key.
- **Recording an unanswered message as failed.** Rejected: it may have been delivered, and a failed
  message makes room under every cap.
- **The client's key, hashed, as the message key.** Rejected: it keeps a value of the client's in a
  fact for good, and the row id already identifies the operation.

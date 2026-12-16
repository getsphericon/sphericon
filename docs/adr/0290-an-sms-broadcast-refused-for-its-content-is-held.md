---
status: accepted
build: [2896, 2897]
---

# An SMS Broadcast refused for its content is held

> Amends [[0079-one-outbound-send-for-every-channel]] (the set of refusals) and extends
> [[0269-a-broadcast-that-bounces-too-much-is-held-until-a-person-continues-it]] to SMS.

## Context

A carrier or a provider may refuse a text for what it says. Twilio reports it as 30007, which the app reads as
`ambiguous`, so a Broadcast goes on and fails its Recipients one by one, each failure hurting the sender's standing.

One such refusal proves little: a filter may act on one carrier or one number.

## Decisions

- **The closed set of refusals gains `content`**: the text was refused, not the account or the number. Twilio's
  30007 is one. It suppresses no one.
- **An SMS Broadcast is held when at least 10 of its messages were refused for their content and they are at least
  5% of what it has sent**, whether the refusal is the answer to the send or a later report.
- **It is a Hold with a reason of its own, `content_refused`**, with the rules of `high_bounces`: that Broadcast
  alone, it Needs attention, a Member continues or cancels it in the console, and a continued one is not held for
  it again.
- **Broadcasts only**, for the reason ADR 0269 gives.
- **The limits are ADR 0269's, by analogy.** No provider publishes one.

## Considered options

- **A Hold on the first refusal.** One carrier's filter would stop a whole Broadcast.

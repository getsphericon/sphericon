---
status: accepted
build: [2836]
---

# A Broadcast that bounces too much is held until a person continues it

> **Amended by [[0398-the-queue-holds-a-few-recipient-jobs-of-each-sending-account]]:** the wake puts the held Recipients back in the backlog and queues them
> within the places of their account.

> Amends [[0011-deliverability-rate-metrics]] (the core acts on hard bounces, within one Broadcast) and
> [[0209-needs-attention-is-a-page-with-an-entry-in-the-navigation]] (a new reason of a held Broadcast).

## Context

Nothing stops a Broadcast to a bad list once it has started. The Provider limit and the Send cap bound
its speed and volume (ADR 0023, ADR 0067) and read no result. The Abuse detector runs hourly, judges
nothing below 1,000 sends, stops the whole Workspace and exists only on a `saas` Instance (ADR 0026).
A self-hosted Instance has nothing, though its own domain and provider account are what a bad list costs.

Within the first hour a send can be judged by its hard bounces only. Complaints come when people read
their mail, Gmail reports none per message, and soft bounces are reported after the provider has retried
for hours. Hard bounces need few messages: a list that bounces at 5% is told from one at 1% by about
110 results, while complaints at 0.3% and 0.1% need over 3,000.

## Decisions

- **An email Broadcast is held when at least 10 of its messages bounced hard and they are at least 5% of
  what it has sent.** The check is made when a bounce of the Broadcast is recorded. Soft bounces and
  Sender rejections (ADR 0267) do not count: they say nothing about the list.
- **It is a Hold, with a reason of its own, `high_bounces`**, on that Broadcast alone. The Recipients not
  sent to stay pending; other Broadcasts, Automations and Transactional sends go on.
- **Only a person lifts it.** The other reasons lift when their cause is gone; bounces that happened stay.
  A Member who may send Broadcasts either continues it or cancels it (ADR 0150). Continue is in the
  console only: `/api` and MCP show the reason and can cancel, and cannot continue, since the decision
  rests on knowing the list.
- **A continued Broadcast is not held for its bounces again.** The person has seen the figure. The Abuse
  detector still reads the Bounce rate.
- **It needs attention** as any held Broadcast does, with its hard bounces, what it has sent and what is
  left.
- **The limits are the core's, the same in every install, and not configurable.** 5% is where the Abuse
  detector warns. Ten bounces keep a small send from being held for two dead addresses. Both are our
  choice, not a provider's figure.
- **Broadcasts only.** An Automation sends a few messages at a time, and holding it would stop everyone
  already in it for the bounces of those who entered last.

## Considered options

- **A stepped first send**: a random slice to the Contacts never mailed before, the rest once its results
  are in. It stops a bad list earlier, and it delays every good first import by the wait, needs a meaning
  of "never mailed" for a Contact with several Destinations, and must decide what to do when no results
  come. Reconsidered if Broadcasts turn out to finish before their bounces arrive.
- **A warning before Schedule only.** It knows nothing about the list yet, and a scheduled send has nobody
  watching it.
- **Pause and Resume for any Broadcast.** ADR 0150 declined it, and this does not bring it back: Continue
  exists only for this Hold.
- **Counting complaints too.** In the time a Broadcast takes there are too few to judge.

## Consequences

- A fast Broadcast may finish before enough bounces are reported. The hold limits the damage of a long
  one; it does not promise to stop a short one.
- An Integration that reports no bounces (SMTP without an Inbound adapter) never triggers it. Needs
  attention already says that such an Integration reports nothing (ADR 0232).
- An import that starts an Automation for a bad list is not covered.
- At exactly 5% a list is held about half the time. The rule is a screen for lists clearly above it.

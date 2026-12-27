---
status: accepted
build: done
---

# A maximum per 24 hours is a rolling count, and Broadcasts leave its last tenth free

> **Amended by [[0408-a-provider-says-why-it-did-not-answer-and-how-long-to-wait]]:** a send the
> provider put off waits as long as the provider asks, up to 6 hours, and not an hour at most.

> **Amended by [[0409-the-connections-bucket-alone-sets-the-pace-of-a-send]]:** the rate per second of a send stopped before the provider was called
> is given back when the send was waiting for its slot.

Amends [[0023-send-rate-limit-per-integration]] (the daily bucket, the effective rate, a Deferral's
ceiling), [[0067-the-send-cap-is-the-platforms-limit-the-provider-limit-the-customers]] (the Send
cap's bucket and estimate), [[0327-a-connection-owns-its-accounts-standing-and-its-provider-limit]]
(what the Connection's row holds) and
[[0398-the-queue-holds-a-few-recipient-jobs-of-each-sending-account]] (the pace of the queue).

## Context

The Provider limit and the Send cap kept their maximum per 24 hours in a token bucket as large as the
maximum and refilled over the day. A full bucket let the whole maximum out at once and as much again
over the next 24 hours, so a day could hold twice the maximum. The provider counts what went out over the last
24 hours, refuses the rest and may put the account under review. One large Broadcast also spent all of
the maximum, and an Automation's messages of that day waited behind it.

## Decisions

- **A maximum is a count of the last 24 hours.** The limiter's row holds the messages that went out by
  the hour of the clock (`sent_by_hour`): the running hour and the 24 before it. The messages of an hour come back when all
  of it is a day old, so one may come back up to an hour later than at the provider, never earlier.
  The rows of sent messages are not counted at a reservation: that read grows with what was sent, and it
  cannot be locked against another worker.
- **The last tenth is the Daily headroom.** A Broadcast's message goes while the messages counted, of
  every source, are under the maximum less a tenth of it, rounded down (45,000 of 50,000; all of a
  maximum under 10). An Automation, a confirmation and a preference message may use the whole maximum. A Transactional message is
  never delayed and always counts, also past the maximum. The share is fixed in code: a setting would
  ask a customer for a number they have no way to judge.
- **The maximum is a ceiling, not a pace.** A Broadcast goes at the rate per second until its part is
  spent, waits, and goes on by itself. 120,000 Recipients at 50,000 a day go as 45,000, about a day
  later 45,000 more, then 30,000.
- **One rule decides and estimates.** `internal/domain/sending/stateless/dailylimit` says whether a
  message may go, when the next one may, and when the last of many goes
  ([[0312-a-domain-rule-lives-in-a-stateless-package-and-the-operation-around-it-is-the-shell]]). The estimate counts what the
  other sending Broadcasts under the same limit have left; the messages of other accounts are taken to go
  first under the Send cap they share. The Recipients of a Local-time schedule count from their
  due moments. Automation and Transactional sends to come are not guessed, so
  every text says "about".
- **The Provider limit and the Send cap follow the same rule**; with both, the stricter decides.
  `providerlimit` reads both rows under their locks, asks the rule and writes the result, in one
  transaction. A refusal writes nothing.
- **Only a message that went out, or may have, is counted.** It is counted before the provider is called and
  given back when it certainly did not go out:

  | What happened                                                                          | Maximum per 24 hours, Provider limit | Maximum per 24 hours, Send cap | Rate per second |
  | -------------------------------------------------------------------------------------- | ------------------------------------ | ------------------------------ | --------------- |
  | The provider took the message                                                          | counted                              | counted                        | spent           |
  | No answer ([[0245-a-send-goes-out-at-most-once-and-an-unanswered-one-is-unconfirmed]]) | counted                              | counted                        | spent           |
  | A definite refusal, retried or for good                                                | given back                           | given back                     | spent           |
  | Stopped before the provider was called                                                 | given back                           | given back                     | spent           |

  The Provider limit counts calls and the Send cap messages: of a message to several chats each refused call
  comes back alone, and the message only when no chat took it or may have. The copies of an email come back
  with it. A message comes off the hour it was counted in. A refused call was still a call to a provider
  that may be asking for fewer, so the rate per second keeps it.

- **No provider documents whether it counts a call it refuses.** The wording of WhatsApp's and SES's limits
  suggests they do not. If one does, the app makes at most as many calls too many as it gave back, and the
  provider refuses them.
- **A quota spent at the provider needs no wait of its own.** Its Deferral waits an hour, and the waiting
  jobs keep the places of their account
  ([[0398-the-queue-holds-a-few-recipient-jobs-of-each-sending-account]]), so a Broadcast does not run on
  through its backlog.
- **A raised limit is noticed within 10 minutes**, for both. A Deferral of the Provider limit waited up to
  72 minutes. One the provider itself caused ("too fast", "quota exceeded") keeps its ceiling of an hour:
  nothing of ours lifts it.
- **The Broadcast stays _sending_ while it waits.** It is a Deferral, not a Hold. The console and both
  APIs say when sending goes on.

## Considered and rejected

- **A smaller bucket with an even refill**: a fifth of the maximum at once and the rest over the day.
  No 24 hours pass the maximum, and it needs no migration, but a Broadcast of 30,000 at 50,000 a day
  takes about 12 hours instead of 36 minutes at 14 a second.
- **Finer hours** (minutes, or the moment of each message): the message comes back sooner, for a row
  many times larger that every send writes.

## Consequences

- The estimate counts messages, and the Provider limit counts calls: for a Telegram Contact with several
  chats the maximum per 24 hours is spent sooner than the estimate says. Its rate per second is
  weighed by calls.
- The old columns (`day_tokens`, and `refilled_at` of the Send cap's row) are dropped in the release after this one
  ([[0368-a-removal-takes-two-releases]]). The counts start empty: for the first
  24 hours after the upgrade the limits do not know what went out before it. The same holds for a
  Connection or a Workspace that gets its first limit: with none, nothing is counted.
- A message is given back after its claim is settled, in a transaction of its own. A give-back that fails is
  logged and changes nothing else, and a worker may die before it: the count may be too high, never too
  low.
- A refused message whose outcome then cannot be written ends Unconfirmed once its claim lapses, and is not
  counted: the refusal was certain, though the message no longer shows it.
- While a quota is spent at the provider, the few jobs of the account go on asking once an hour for as long as
  it stays spent: their refusals no longer fill our own count, which used to stop them within the day.
- A reservation is a transaction with a locked read and a write for each limit that applies, where
  one limit used to be a single update.

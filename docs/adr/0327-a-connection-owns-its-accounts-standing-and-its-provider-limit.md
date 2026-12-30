---
status: accepted
build: [3371, 3372, 3373, 4062, 4092, 4203, 4307]
---

# A Connection owns its account's standing and its Provider limit

> **Amended by [[0406-broadcasts-leave-a-tenth-of-a-maximum-per-24-hours-free]]:** the Connection's row counts the messages of the last 24 hours by the hour, and a Broadcast leaves
> the last tenth of the maximum free.

> **Amended by [[0403-a-whatsapp-number-has-a-limit-and-a-standing-of-its-own-under-its-connections]]:** an
> Integration may have the per-second limit its Provider reports for that route, under its
> Connection's, and a refusal that is about one route holds that Integration alone.

Amends [[0023-send-rate-limit-per-integration]], [[0067-the-send-cap-is-the-platforms-limit-the-provider-limit-the-customers]],
[[0168-state-written-by-jobs-lives-beside-the-edited-row]] and
[[0292-a-connection-can-serve-several-sending-integrations]] (where the limits and the provider's
readings live).

## Context

ADR 0023 put the Provider limit on the Integration "because the provider account is what actually
limits". When ADR 0292 let one Connection serve several Sending integrations, the account and the
Integration stopped being the same thing, but the limit, the quota the provider reports and what it says
about the account (that it stopped it, that it is in its sandbox, that it refuses its credentials) stayed
on each Integration. Two email Integrations through one SES account each read the account's standing on
their own: when one read finds the account shut down, the other keeps sending into it until its own read
runs. Every send works out the account's quota again as the lowest of its Integrations' readings. A
provider that reports no quota (an SMS account, a Telegram bot) has no account limit at all, so two
Integrations at 10 a second send 20 a second through one account. SES reports its quota per account and
Region, never per sender.

## Decisions

- **The Provider limit is the Connection's**: the lower of the quota the provider reports for the account
  and the one a user sets on the Connection, the user's on a tie, shared by every Sending integration
  through it. An Integration has no limit of its own; a cap on one route under its account's waits for a
  need. An Integration of a Built-in provider has none: there is no account to protect.
- **What the provider says about the account is the Connection's**: its enforcement, its sandbox, the
  quota it reports, when that was read and when a read failed, and a refusal of its credentials. One read
  per Connection writes it, beside the Connection's row (ADR 0168), and a save of new credentials clears
  it. The time of the last Delivery notice stays the Integration's: it is about the route.
- **A read that succeeds with no quota is an answer, not a failure**: the Provider does not tell its quota
  (an SES-compatible service without the call). It ends an earlier failure, warns of nothing and clears
  what was reported before, so the Provider limit is the user's, or none.
- **A stopped or refusing account holds every Integration through it.** The Connection shows why, in the
  Connections list and as one Needs attention item; each of its Integrations shows that its Connection
  holds it and links there, with no item of its own.
- **A Connection has one status, decided by the server**, and the console only words it (ADR 0305),
  the same wherever it shows: the first of paused, settings unusable, stopped by the provider,
  credentials refused, needs attention, needs setup and working that holds. The holds are ordered as above. A pause
  comes first because a Member set it and nothing is to be done until it is lifted, as Needs attention,
  the Notices to the Owners and an Ad audience's hold already read it. Needs attention covers
  probation, the sandbox and a provider that does not answer, and the one status covers a Data
  source's trouble too: no authorization (a reception not yet set up by hand is no trouble
  of this kind: with none, the status is needs setup), a delivery to settle, a topic subscription not confirmed,
  a topic or an Import stream no longer offered, and a Warehouse feed that stopped or keeps failing,
  as Needs attention tells of it. A quota that could not be read and a spent Provider
  limit are not in it: mail goes on, or goes on later by itself. The status of a sender is its own.
  The console's read names each of these troubles that holds, a paused or held Connection's too,
  and the status says them in its details.
- **A Built-in provider is a fact about the Provider**, from its manifest, never read from an
  Integration having no Connection: an Integration of any other Provider without one is a fault.
- **The Owners are told when sending through a Connection stops**: at once, in one Notice for each stop,
  when the provider stops the account, when it refuses the credentials, or when the app cannot use the
  stored settings ([[0349-an-adapter-reads-older-settings-and-a-fault-stops-one-connection]]). A refusal
  of one Integration alone ([[0403-a-whatsapp-number-has-a-limit-and-a-standing-of-its-own-under-its-connections]])
  is told the same way. No threshold is needed: each is an answer, not a failure that may pass. No reminder
  follows. The Owners are told of what Needs attention shows, so a paused Connection, or one with no
  enabled Integration, is not told of.
- **Probation is told once too**: mail still goes, and there is time to prevent the stop. The sandbox is not
  told: it is a setup not finished yet.
- **The end of a stop or a silence is told to those who were told of its start, and only to them**, and the
  end of a stop only when sending resumes without the Owners: the provider lifts it, or a later manifest reads
  the settings. What was held then goes out by itself, perhaps days later. An Owner who saved new credentials
  knows. The Connection's provider state keeps the moment each Notice was queued, written in the transaction
  that queues it, and a save of new credentials clears it. So a stop undone before its Notice, or found while
  the Connection was paused, has no end to tell, and a probation that follows such a stop is told by itself. An
  end told of a Connection that sends nothing has words that do not speak of sending, and one of a Connection
  that something else still holds promises no sending.
- **A failed read of the quota is not told of by a Notice.** The last known values stay and mail goes on, so the
  console's warning is enough. Its usual cause is a missing permission, and a Notice about it would teach
  people to skip the one that matters.
- **A provider that answers no send of one account for an hour is told of too.** Its sends are put off, not
  held ([[0351-a-failing-provider-is-paused-and-never-takes-every-worker]]), so nothing else says that they
  wait. The start of the silence is kept beside the account's standing: the first pause of the account's calls
  that a send meets writes it, so every replica reads the same start, and a restart does not lose it.
  - An hour, because the mail goes out by itself once the provider answers: a short outage needs nobody. A
    Webhook endpoint waits two hours, but it is then disabled
    ([[0039-outbound-calls-to-third-party-hooks]]).
  - Only while mail waits: an account with nothing to send harms no one. Something waits while a send put off
    for the silence is due to try again, or was at most 3 minutes ago.
  - Also when the provider is down for everyone: the mail waits all the same, and an Instance with one account
    cannot tell the two apart. A remote executor that cannot be reached is the operator's fault to mend, and is
    never told to the Owners as the provider's silence: it neither starts one nor ends one, and its time is left
    out of the hour.
  - Needs attention shows it from the same moment, as degraded: the mail goes out later.
- **Only an answer to a send ends a silence**, a refusal among them. A check of the Connection and a read of the
  quota neither start, continue nor end one: the calls of an account can be answered while its sends hang, as a
  breaker does not take an answered check for a recovery
  ([[0351-a-failing-provider-is-paused-and-never-takes-every-worker]]). The waiting messages are the test calls,
  and no job asks the provider whether it is back. New credentials clear the silence, which was of the old ones.
- **A silence lapses when nothing has waited for it for 15 minutes**, told or not: the item leaves Needs
  attention, and no Notice follows, since nobody knows that the provider answers. So a message being tried,
  which is not among the put-off ones for that moment, does not drop the item. A later silence is a new one,
  with its own hour and its own Notice.
- **The send is what learns of a silence.** A breaker knows an account by its credentials and no Connection, so
  the send path listens to what its calls heard and writes it: a pause starts the silence, another silent
  call continues it, an answer ends it. A sweep every minute queues a job for each Connection whose silence is
  due to be told or has lapsed.

## Known limits of the silence

- **A remote executor is told apart by how its call ended.** A call that left and ran out of time is read as
  the provider's silence, so an executor that hangs itself is told to the Owners as one.
- **A pause of the Provider's breaker counts for every account of it**, one that never failed among them,
  until a call of that account is answered.
- **Whether something waits is what the sends last wrote.** A Broadcast cancelled after its sends were put off
  still counts until the latest moment one of them was put off until, and 3 minutes more.

# Send rate limit: a ceiling of the provider account, with Deferral as a third Outcome

Broadcast and Automation sends were limited only by the number of workers of one queue shared by every Workspace.
Nothing knew the provider's own limits (SES: messages per second, messages per rolling 24 hours), so a large send
against a new or sandboxed account tripped the provider's throttling and endangered the sender's reputation. We add
the **Provider limit** (GLOSSARY) and a new reversible Outcome, **Deferral**.

## Decisions

- **The ceiling mirrors the provider account, so it is the Connection's**: a maximum per second and a maximum per
  rolling 24 hours, shared by every Sender through the Connection
  ([[0327-a-connection-owns-its-accounts-standing-and-its-provider-limit]]). It is the lower of what the provider
  reports for the account (SES `GetAccount`) and what a user sets, the user's on a tie; with neither, as over SMTP,
  whose remote limit is unknown, there is none. A route its provider limits by itself has a limit per second of its
  own under it ([[0403-a-whatsapp-number-has-a-limit-and-a-standing-of-its-own-under-its-connections]]). A Connection
  belongs to one Workspace, so one Workspace's backlog spends no other's limit. A user may set 1 to 10 000 per second
  and 1 to 100 000 000 per 24 hours.
- **The Workspace's Send cap is another limit, with another owner.** It is the platform's, exists on a `saas` Instance
  only, and a spent one is a Deferral too
  ([[0067-the-send-cap-is-the-platforms-limit-the-provider-limit-the-customers]]).
- **The provider's quota is read when the Connection is saved and then hourly**, because SES quotas grow as an account
  matures. The save queues the read as a job, so its result shows shortly after and not in the save's own response. A
  failed read (a missing `ses:GetAccount` permission, a timeout) never blocks sending and raises a warning. It keeps
  the last known values: a transient blip must not lift a ceiling.
- **The maximum per second is a token bucket, and it alone sets the pace.** A send short of a token by a moment waits
  for its slot in its worker, and a longer wait is a Deferral
  ([[0409-the-connections-bucket-alone-sets-the-pace-of-a-send]]). Only a few jobs of an account are in the queue at a
  time ([[0398-the-queue-holds-a-few-recipient-jobs-of-each-sending-account]]).
- **The maximum per 24 hours is a rolling count by the hour, a ceiling and not a pace.** A Broadcast leaves its last
  tenth free ([[0406-broadcasts-leave-a-tenth-of-a-maximum-per-24-hours-free]]).
- **The bucket stores the messages it holds**, not a fraction of its ceiling, and its balance is never rescaled: the
  time since the last write refills it at the ceiling in force at the call, capped at it. A debt from Transactional
  sends stays the same number of messages when the ceiling changes, and a raise shortens the wait at once.
- **Where it is reserved:** inside Outbound send, after Send-eligibility and the Hold checks and before the provider
  call, so Skipped or Held messages never spend capacity. A reservation spends every limit that applies or none.
- **Broadcast and Automation are limited; Transactional is not delayed** (ADR 0015: it stays synchronous) **but still
  counts**: it spends without waiting, also past the limit, which makes later Broadcast and Automation sends wait
  longer. Platform mail from the Instance's System sender is out of scope.
- **A spent limit is a `Deferral`, not a `Hold`.** The source is healthy, only busy, so there is no hold reason, no
  attempt is consumed, and a Broadcast stays `sending`. The caller asks again after the computed time until capacity
  returns, at least about a second and not the fixed 15 minutes of a Hold, plus some jitter. The wait grows with the
  sends of the source queued ahead, since each needs a token first. A send that found no call free at its account
  waits for a call to end instead, so its wait does not grow with them
  ([[0351-a-failing-provider-is-paused-and-never-takes-every-worker]]). A wait for a limit is at most 10 minutes, so
  that a raised limit is noticed. The UI shows progress and an estimate, not a blocked state.
- **A provider's reply meaning "too fast"** (SES `Throttling`, daily quota exceeded) is a Deferral too; the limit is
  not tuned by it. Transactional never returns a Deferral, a provider's reply included: it stays a retryable error (the
  claim is released) and the caller retries.
- **A Broadcast that cannot send is held, not paced.** Its Sender, its limits and what holds it come from one lookup,
  the Send route, which planning and Outbound send both ask.
- **State lives in Postgres**, reserved in the transaction that locks its rows; no Redis. It is a small package of our
  own, since no ready library fits: `ratelimiter-pg` (checked) has 15 commits and no releases, is token-bucket only (no
  rolling 24-hour window), and owns its table and migrations outside Atlas; River Pro (checked) has concurrency limits
  but no rate limiting.
- **A daily cap per Sending domain is reserved in the model, not built.** It is the reputation lever a warm-up ramps.
- **Core/EE boundary** (ADR 0014): the limit is core. Only **warm-up automation** (a schedule that moves the ceiling,
  plus dedicated-IP management) is EE. The core exposes the ceiling and no plugin interface; an interface appears when a
  second consumer exists. A warm-up ramp, when built, changes volume only: it never simulates opens, clicks or replies
  to build engagement (M3AAWG Sender Best Common Practices; the Spamhaus ESP guidelines treat such a service as a
  listing risk).

## Considered options

- **The limit on each Integration.** We did this and dropped it: once one Connection could serve several, two at 10 a
  second sent 20 a second through one account.
- **Pacing when a job is queued**, each a step of the limit after the one before. We did this and dropped it: the
  queued moments fell behind and the account waited for River's next pass, so a high limit was not reached (33 a second
  measured at a limit of 50).
- **A token bucket for the 24 hours too.** We did this and dropped it: a full bucket let the whole maximum out at once
  and as much again over the next 24 hours, so a day could hold twice the maximum.
- **River's own limiting.** River offers only `MaxWorkers` per queue; there is no rate limit or per-key limit. A
  queue-wide cap would also starve unrelated Workspaces, the failure reported for Oban's per-queue limit.
- **An instance-wide message rate with a blocking `sleep` (Listmonk).** Breaks multi-tenancy and pins a worker for the
  whole wait.
- **Cron plus a per-run `--limit` (Mautic).** Throughput is bounded by cron frequency, not a rate; concurrent runs
  duplicate sends.
- **Redis limiters (`redis_rate`, `mennanov/limiters`).** Mature, but add a service the stack does not have.
- **A workflow engine with native per-key limits (Hatchet).** The right semantics, but it replaces River and the
  Outbound send chokepoint (ADR 0015) for one feature.
- **Treating a spent limit as a `Hold`.** A Hold means the source is blocked for an external reason and shows a reason
  in the UI; a busy source is neither.
- **Rescaling the bucket when the ceiling changes.** It would need a stored ceiling.

## Consequences

- Postgres takes a locked read and a write per limit for each limited send; revisit only if a single account approaches
  thousands of messages per second.
- Two Workspaces that connect the same provider account get separate limits, so their combined rate can exceed the
  provider's. Accepted: Workspaces are isolated by design.
- Staying under a ceiling is not the same as warming a sending identity: the core does not say that the ceiling is the
  right one for a cold domain.

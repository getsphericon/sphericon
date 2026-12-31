# Outbound send: one module, one message record, two outcome scopes

Every message sphericon sends **on a Workspace's behalf**, on every Channel
([[0079-one-outbound-send-for-every-channel]]), passes through **one module, Outbound send**. It owns everything
between "this message is wanted" and "the provider accepted it": Send-eligibility, the Workspace freeze check, the
Sending-domain gate, rendering, the unsubscribe footer and RFC 8058 headers, DKIM signing, the provider call, and the
record of what happened. The surfaces keep only what is genuinely theirs: choosing _who_ gets _which_ content _when_
(audience planning, scheduling, enrollment progress, the HTTP contract).

Before this, each surface re-implemented that pipeline and the copies had drifted: a Broadcast checked eligibility only
when planning (an unsubscribe landing before the send still got mail), a missing tracker silently shipped marketing
mail with no unsubscribe link or header, a template error was swallowed and the raw template was sent, and `email.sent`
was published three different ways. Workspace suspension (ADR 0007) had no single place to be enforced at all.

## Scope: what is and is not an Outbound send

- **In:** Broadcast, Automation step, Transactional, the double opt-in confirmation email ([[0013-double-opt-in-confirmation]])
  and the Preference page's fresh link. The last two go to a Destination on the Workspace's behalf, so they need
  Suppression, the freeze check, the domain gate and signing.
- **In, without a record:** the **Test send**. The author names the address explicitly, so it skips Send-eligibility and
  writes no Outbound message and no sent Event, but it still passes the freeze check and the Sending-domain gate and is
  DKIM-signed: a suspended Workspace sends nothing, test or not. While the Workspace has no verified Sending domain, the
  System sender may send it instead, to the asking User only ([[0041-test-send-falls-back-to-the-system-sender]]). On
  the `site` Channel it is a stored message to a Contact the author picks
  ([[0371-a-site-message-is-plain-text-with-one-link-and-its-test-send-lives-for-an-hour]]).
- **Out:** platform mail to sphericon's own Users: welcome, email verification, password reset, member invitations, and
  the "sending domain no longer verified" owner notice. It is sent by the Instance's System sender, is not scoped to a
  Workspace's Sending domain, and must keep working while a Workspace is suspended or unverified (the owner has to be
  able to read the notice).

## Decisions

### One Outbound message record per send

- **Each send claims an Outbound message row before the provider call**, on a unique `(workspace, idempotency key)`
  index, and records the outcome and publishes its sent Event in one transaction. The idempotency key is a required
  input, unique per logical send (broadcast recipient, enrollment and step, the row of a Transactional request's
  `Idempotency-Key`), so job retries and client retries share one mechanism. The row carries the surface and its
  reference, the Sending source, the Sending domain, the provider message id and the outcome.
- **A Broadcast recipient stays the frozen audience snapshot and points at its message.** It holds no delivery state of
  its own, and every recipient of a Broadcast that ran to its end has exactly one message: one that cannot go out ends
  with a Failed one, recorded by Outbound send.
- **It stores provenance and outcome, never rendered content.** The by-reference rule of ADR 0005 and the copy rule of
  ADR 0003 decide which content the caller passes in.
- **The database enforces one message per logical send**: at most one Outbound message with a Broadcast recipient's
  reference, and at most one with the same Enrollment and Step, within a Workspace. These unique keys hold whatever the
  idempotency key's string format: a retry reuses its message rather than creating another under a different key. Links
  cleared by Erasure or retention do not make unrelated historical messages collide.
- **The record gives every sent, delivered or clicked Event a uniform envelope** (surface reference, Sending source,
  Sending domain, provider message id), which ADR 0011 needs. The Complaint and Bounce rates stay flow rates with no
  correlation of a send with its feedback, as decided there; the record makes correlation _possible_, it does not change
  that decision.

### Two outcome scopes: per-recipient is final, per-source is reversible

The module returns a typed outcome and the caller decides what to do with it:

- **Per-recipient, final for that destination:** `Sent` (accepted by the provider), `Skipped` (Suppression, Unsubscribe,
  missing Confirmation, a Broadcast over the Frequency cap), a permanent failure of that one message (a render error on
  that contact's data), or `Unconfirmed` (below). Temporary provider failures are retryable errors, retried by the
  caller's queue.
- **Per-recipient, reversible:** a **Deferral** of a marketing SMS outside the recipient's Sending window
  ([[0134-marketing-sms-waits-for-the-workspaces-sending-window-in-the-recipients-time]]) or of an Automation's send over
  its Destination's Frequency cap ([[0137-a-frequency-cap-limits-marketing-messages-per-destination]]).
- **Per-source, reversible:** a **Hold** (Workspace suspension, Staff hold, a Sending domain that is no longer verified,
  a missing Sender) and a **Deferral** of a source that is only busy ([[0023-send-rate-limit-per-integration]]). The
  caller must **not** burn recipients on these: a Broadcast pauses with its remaining recipients still pending,
  Automation Enrollments are held, a Transactional request held gets a 4xx. Treating a freeze as a per-recipient skip
  would consume the rest of a mid-flight Broadcast so that nobody receives it after the unfreeze, contradicting
  "reversible" in ADR 0007 and "live property" in ADR 0010.

**What resumes a Hold.** The caller defers, it does not poll for an unfreeze: it asks the module again after a fixed
wait, and spends no attempt, so a long hold never exhausts them. A Broadcast recipient's job snoozes; an Automation's
held step reschedules itself and leaves the Enrollment active on the same step. A Broadcast records the reason while any
of its recipients is held and clears it when one sends, which is the visible "held" state in the UI; a mid-flight
Broadcast stays `sending`, and a hold found when planning leaves the status as it was (the plan simply runs again later).

A template syntax error affects every recipient, so templates are validated (without recipient data) when a Broadcast is
planned and the Broadcast fails as a whole, before any recipient row exists; a render error on one contact's data fails
only that message.

### At most once

- **A send goes out at most once** ([[0245-a-send-goes-out-at-most-once-and-an-unanswered-one-is-unconfirmed]]). The
  attempt records that it hands the message over just before the provider call. An answer that does not say whether the
  provider took it, or a lease that ran out after that mark, ends the message `Unconfirmed`: final, never resent, and
  counted as possibly sent.
- **Taking over a pending claim needs a lease, and every write is fenced.** A claim left pending by a crash and one whose
  request is still in flight look identical, so a retry may take a claim over only once its lease has ended and only
  while it bears no hand-over mark. Otherwise a repeat call gets "in progress" (409 for Transactional; for queue jobs a
  short snooze, never a spent attempt). Every write an attempt makes to its row is conditional on the attempt number it
  holds and on the row still being pending, so an attempt that outlives its lease never records over the one that took
  the claim: a lost claim surfaces as "in progress" and records nothing.
- **The time a message was first claimed never moves.** It is the message's public creation time; the lease and the
  attempt are kept apart from it.

### The order of the checks

- **Replay, the Erasure check, the holds (the Workspace freeze first), the targets, Send-eligibility of each target, the
  Sending window, then the Frequency cap together with the claim; then rendering, the Provider limit and the Send cap,
  and the provider call.** A final Outcome outranks a temporary one: an unsubscribed Contact's send is Skipped, never
  deferred. The Frequency cap is counted under the Destination's lock, in the claim's transaction
  ([[0178-a-frequency-cap-counts-each-destination-a-message-is-claimed-for-after-eligibility]]).
- **A send Skipped by Send-eligibility is recorded as a decided message without a claim**: nothing goes to the provider.

### Eligibility is one destination-keyed rule, evaluated per message at send time

Send-eligibility (ADR 0001, 0013) is a single rule keyed by (channel, Destination); a Transactional destination may have
no Contact. Broadcast planning uses its batch form (a join from Contact to destination) to select the audience cheaply,
but the authoritative decision is made for each message at send time and is fail-closed: if the check cannot be made, the
message is not sent. There is no second, hand-written point-lookup implementation of the layers, and the Workspace's
switch that sends marketing email only to a Verified address (ADR 0428) is read inside the rule, never passed in by callers. The rule takes its mode as a closed
type (marketing with its Sending source, transactional, a confirmation the Workspace asked for, one the person asked
for), so an empty Sending source never stands for transactional.

### Marketing sends fail closed on unsubscribe

A Broadcast or Automation message that cannot get its unsubscribe footer and RFC 8058 headers (ADR 0012) is a failed
send, never a send without them. Transactional sends carry neither, by design.

### Transactional stays synchronous

The `/api` request calls the module directly and returns its outcome. Queueing it would add latency to password resets
and OTPs and an "accepted but not sent" state for the client to reason about.

## Considered options

- **Only a common Event envelope instead of one message record.** Cheaper, and it fixes the missing Sending-domain stamp,
  but it leaves delivery state and the claim and replay logic in three places. The product is greenfield, and the record
  is the one primitive that serves idempotency, per-message status, provider correlation and an activity log.
- **Keep Transactional outside the module.** It needs the same Suppression, domain gate, freeze check and signing;
  separating it recreates the duplication this ADR removes.
- **Eligibility only at planning time (what Listmonk does).** A late unsubscribe or Suppression still sends within the
  already-fetched batch.
- **At-least-once delivery.** We did this and dropped it: a claim whose call timed out was sent again, and no provider
  takes a deduplication token, so a duplicate could not be prevented. A duplicate receipt or campaign email is the
  failure a customer notices and cannot undo; an Unconfirmed message is visible.
- **The start of the lease as the claim's fence and as the message's time.** We did this and dropped it: a takeover moved
  the message's public time, and a released claim fell out of every Usage figure.
- **The claim before the targets and Send-eligibility.** We did this and dropped it: a Frequency cap checked with the claim
  would defer a send to a Contact who has unsubscribed.
- **An external workflow engine for the send pipeline.** Branching, the reason to look at one again, runs on River
  ([[0122-an-automation-branches-into-nested-paths-that-rejoin]],
  [[0124-an-automation-chooses-a-path-by-condition-by-weight-or-by-an-awaited-event]]).

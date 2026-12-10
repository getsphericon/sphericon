---
status: accepted
build: [2421]
---

# A failed verification mail is requested again, never recovered

> Amends [[0223-sign-up-shows-when-verification-mail-can-be-requested-again]]: replaces its
> "Recovering verification mail" section. Amends [[0105-a-notice-is-a-reaction-to-a-domain-event-and-an-event-need-not-belong-to-a-workspace]]:
> withdraws the amendment that queues Sign-up verification mail without a System sender.

ADR 0223 kept a failed verification Notice in the job queue for its 30-day retention so that an
operator could requeue it after repairing the System sender. That made the queue the store of the
Notice's state: the send job was snoozed to outlive its failure, its outcome was kept in the job's
metadata, and a recovery command read the queue's rows to decide what to send again. The person
waiting for the mail already has the remedy: Sign-up offers another link, with the waits ADR 0223
publishes.

## Decision

- A verification Notice is sent like every other Notice. The queue retries a temporary failure (a
  timeout, a provider error, a rate limit) until the one-minute wait before the next request ends.
  After that, or on a permanent failure, the send ends, and nothing sends that Notice later.
- The person asks for a new link from Sign-up. The waits and limits of ADR 0223 are unchanged. No
  operator recovery requeues an old Notice, and there is no `sphericon verification-mail recover`.
- With no System sender, no verification Notice is queued, as with every other Notice. An Instance
  that requires email verification (`saas`) does not start without a system email provider
  (ADR 0060), so a person who must verify always has a sender.
- A missing System sender or a configuration refusal still raises the
  `SphericonVerificationMailSenderConfiguration` alert: the operator repairs the sender, and links
  requested after the repair go out.

## Considered options

- **Recovery from a record of each Notice's sending, outside the queue.** It would make recovery
  independent of the queue's layout and retention, but it keeps an operator procedure for what the
  person's own request already does, with the checks for superseded and expired links that a new
  request makes unnecessary.
- **Keep the queue as the store of failed Notices.** Recovery depended on the queue's private
  layout and its retention window, and the worker carried a separate path for one kind of Notice.

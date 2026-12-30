---
build: [2812, 2813, 2814, 2815]
---

# A rejection of the sender is its own bounce, and suppresses no one

## Context

A Mailbox provider rejects mail that fails authentication, or that its policy refuses, with a permanent code
such as `550 5.7.26`. The address is fine; the sender is not. A permanent bounce is a hard bounce whatever its
code, so it suppresses the Destination at once and only a Member lifts it, one at a time. Read as a hard
bounce, one DNS mistake suppresses every Gmail recipient mailed that day, and reads as a dirty list in the
Bounce rate, on which a Workspace can be frozen. Postmark's adapter reports such a bounce as soft; SES and
Mailgun report it as permanent.

SES also keeps a suppression list of its own and puts hard bounces on it. A later send to a listed
address is not attempted and comes back as a permanent bounce. AWS does not document whether a policy
rejection puts an address there; if it does, reading that second bounce as hard would suppress the
address after all.

## Decisions

- **A Sender rejection is a third kind of bounce**, beside hard and soft: the receiving side refused the
  sender or the message, not the address. `bounceKind` is `sender` on the `email.bounced` Event and in
  the webhook. The kind is by cause, not by permanence: a temporary `4.7.x` is one too.
- **The enhanced status code decides, and only the code**: subject 7 (security and policy) and subject
  6 (content), and the codes `x.3.4` and `x.2.3` (the message is too large), `x.1.7` and `x.1.8` (the
  sender's address is bad). Any other code, and a bounce with no code, keeps the provider's verdict of
  hard or soft, or a dead address with no code would never be suppressed.
- **`5.7.1` is the sender's, always.** Gmail mostly uses it for reputation and unsolicited mail;
  Microsoft also uses it for a group closed to outsiders, which is the recipient's policy. The errors do
  not cost the same: one more mail to a closed group is one more rejection, while a wrong Suppression
  silently removes a person who wants the mail.
- **The core decides, once for every Inbound adapter.** An adapter passes the provider's verdict and the
  code.
- **A Sender rejection never suppresses**, however often it repeats, and does not count in a Soft bounce
  run. From one address, a closed group and a block of the sender look the same, and a block lasting a
  week is exactly what would build a run for everyone.
- **It counts in no Bounce rate.** Cleaning a list does not fix a broken DKIM record. The Deliverability
  report shows `sender rejections / sent` beside the Bounce rate, per Sending domain. A report's
  `bounced` stays the count of every bounce, these included, and the activity feed words one as a
  rejection of the sender or the message.
- **A send the provider refused because of its own suppression list is a drop**, not a bounce: SES's
  `OnAccountSuppressionList`, `OnTenantSuppressionList` and `Suppressed`. Nothing was attempted, so it
  suppresses no one and counts in no rate, as Mailgun's `suppress-*` already does.
- **Needs attention says that a Mailbox provider rejects a Sending domain's mail.** The item is per
  (Sending domain, Mailbox provider), `degraded`, while the last 7 days hold at least 20 Sender
  rejections and they are at least 10% of what was sent to that provider. It carries the most frequent
  code and the provider's latest answer, and links to the domain's DNS check. Both limits are our
  choice, not a provider's figure.
- **The Abuse detector does not read it**: no warning and no freeze. The item tells the Workspace, and a
  freeze would also stop the mail other providers accept. Staff see such a Workspace in their list
  ([[0273-the-deliverability-warning-is-the-cores-and-staff-see-who-to-look-at]]).

## Considered options

- **Reporting it as a soft bounce**, as Postmark's adapter does. Rejected: soft means temporary, and this
  rejection lasts until the sender fixes something; nothing could then tell a broken DKIM record from a
  full mailbox.
- **Reading the provider's text to split `5.7.1`.** Rejected: the wording is each provider's and changes.
- **Suppressing after a run of Sender rejections.** Rejected: see above.
- **Counting it in the rate the detector freezes on**, to protect the provider account. Rejected for the
  freeze; a provider may still count these bounces in a rate of its own, which the app does not see.
- **Lifting the wrong Suppressions in a migration.** Rejected: the system would resume mail to
  suppressed addresses on its own.

## Consequences

- The item can stay up to 7 days after the fix. A 24-hour window would lose it between weekly
  Broadcasts.
- An address the provider's own list holds is not mailed until the owner of the provider account removes
  it there; every send to it is a drop. The guide says how.

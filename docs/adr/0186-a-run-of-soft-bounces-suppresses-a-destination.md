---
build: [1746, 1747, 1748]
---

# A run of soft bounces suppresses a Destination

## Context

One soft bounce suppresses nothing, so a Destination whose mailbox is full or abandoned for good would be mailed on every
send, indefinitely. Most marketing platforms suppress after a run, of five to seven soft bounces in a row with a delivery
breaking it, or three of the last five; some count only failures on the recipient's side. Amazon SES's own suppression list
never takes a soft bounce. A full mailbox at Gmail is often the account's shared quota: the practice is to wait a week or
two before giving up on it.

## Decision

- **A Soft bounce run suppresses the Destination**, with the reason `soft_bounce_run`: at least five soft bounces that
  count, with no delivery between them, the first and the latest at least seven days apart. A delivery ends the run, and so
  does a person's lifting of the Suppression: only what comes after the lift counts again. The Suppression is like any
  other: it blocks every surface, Transactional included (ADR 0005), and only a Member lifts it (ADR 0061, ADR 0154), never a
  notice, an agent or the person's Preference page.
- **A soft bounce counts when its enhanced status code (RFC 3463) is about the address or the mailbox**: subject 1
  (addressing) or 2 (mailbox, such as `4.2.2`, mailbox full), without the codes of these subjects that are a Sender
  rejection ([[0267-a-rejection-of-the-sender-is-its-own-bounce-and-suppresses-no-one]]). Any other code is the message's,
  the network's or the sender's and does not count, nor does a bounce with no code: a provider that blocks the sender for a
  week suppresses no one.
- **The code comes with the Delivery notice.** The Inbound adapter passes the provider's code, or maps the provider's own
  subtype to one; with neither, the core reads the first enhanced status code in the notice's reason (the provider's SMTP
  diagnostic).
- **A bounce counts only from a source that reported deliveries when it arrived**
  ([[0232-an-integration-may-take-no-events-and-what-counts-is-decided-when-a-notice-arrives]]): "no delivery between" would
  mean nothing otherwise.
- **The run is read from the Destination's delivery Events**, which exist for an address that is no Contact too, in the order
  of the messages' sending where a notice names its Outbound message, else in the order of reporting. A delivery reported
  late never lifts a Suppression.
- **A Test send's notices do not count.** A notice that matches no Outbound message, while a Test send went to the same
  address through the same Integration, is of uncertain origin and does not count either. This can leave out a genuine
  notice until the Test send's receipt expires.
- **Email only**; the other Channels have their own unreachable verdicts.

## Considered options

- **Never**: the list keeps an address that will not receive, and every send to it is a soft bounce more.
- **A count with no time span**: one outage of a day turns into a Suppression, and five daily sends span only four days.
- **Rules of what counts per provider**: each decides the same thing differently; the enhanced code is the standard every
  provider already speaks.

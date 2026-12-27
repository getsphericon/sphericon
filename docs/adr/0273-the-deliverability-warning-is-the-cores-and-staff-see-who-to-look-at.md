---
status: accepted
build: [2839, 2840]
---

# The deliverability warning is the core's, and Staff see who to look at

> Amends [[0011-deliverability-rate-metrics]] (the warning limits are core, the freeze stays EE),
> [[0026-operator-console-and-abuse-detector]] (the detector freezes and no longer warns, and Staff see
> three more signals) and [[0267-a-rejection-of-the-sender-is-its-own-bounce-and-suppresses-no-one]] (Staff
> see a burst of Sender rejections; it still neither warns nor freezes).

## Context

The Abuse detector has two tiers over 24 hours: it warns the owners and it freezes the Workspace (ADR 0026).
Both exist only on a `saas` Instance with the `staff` feature. The warning is not policing. It tells a sender
that their own domain is at risk, and a self-hosted sender has the same domain to lose and hears nothing.

Both tiers start at 1,000 messages in 24 hours. A smaller sender never reaches that, and neither does a bad
list mailed at 500 a day. Nothing but the two rates brings a Workspace to the attention of Staff.

## Decisions

### One warning, in every install

- **The warning is the core's, a `degraded` item of Needs attention**, per Sending domain. The one in EE
  goes, and the owners get one email per episode, as they do today.
- **It reads the last 7 days.** The Bounce rate warns from 10 hard bounces that are at least 5% of what was
  sent. The Complaint rate warns at 0.1%, once 1,000 deliveries to providers that report complaints are
  counted, the floor below which it is undefined (ADR 0185).
- **The limits are fixed**, as those of the other items over a rate are. The configuration variables of the
  EE warning go.
- **It freezes nothing and holds nothing.**

### The freeze stays as it is

- **It is EE, on a `saas` Instance**, over 24 hours and from 1,000 messages, at its present limits, which stay
  configurable. Freezing a Workspace is the platform's act against a sender it answers for.

### Staff see three more signals

- **The Workspace list of the Staff console can be narrowed to those worth a look**, each with the reason and
  when it last occurred, for 7 days after it:
  - a Broadcast was held for its bounces (ADR 0269);
  - a Mailbox provider rejects a Sending domain's mail, by the limits of the Needs attention item (ADR
    0267);
  - a Sending domain sent more than 1,000 messages in 24 hours and more than twice its busiest day of the
    90 before (the measure of ADR 0272).
- **They change nothing for the Workspace.** There is no review state, sending goes on, and the members are
  not told that Staff look. A Staff member who finds a reason sets a Send cap or suspends, as today.
- **No email goes to Staff.** The list is where they look.
- **An exempt Workspace is not listed.**

## Considered options

- **The warning stays in EE.** It leaves a self-hosted sender to learn of a bad list from their provider.
- **A review state that holds sending until Staff decide.** Every honest newcomer would wait for a person.
- **More signals**: list growth, a burst of Contacts at disposable domains, a new Sending domain on a large
  Workspace, a sign-in from an unusual place. Each needs a measure of its own and is mostly ordinary
  behaviour. M3AAWG suggests watching for a 40% rise in volume, which a weekly newsletter passes every week.
- **Complaints of people who signed up by a form in the last days count for less**, so a bot that types
  strangers' addresses cannot get a Workspace frozen. Declined once On-site forms were built. A bad list sent
  through one's own form would be excused too, and a Mailbox provider counts the complaint whoever typed the
  address. The defence is at the form ([[0315-a-form-submit-that-fails-a-bot-check-is-answered-with-success-and-recorded-as-spam]])
  and in confirmed opt-in ([[0013-double-opt-in-confirmation]]). Reopen when Staff lift a freeze that a bot in a
  form caused.

## Consequences

- A warning may stay for up to a week after its cause is fixed.
- A bad list at 500 a day is seen: its first Broadcast is held, which puts the Workspace on the list.
- A signal is missed if no Staff member opens the list.

# Deliverability rates are the core's: complaints and bounces, per Sending domain

A sender on their own domain needs to know when their mail puts it at risk, and whatever acts on a bad sender
needs a rate to read. This ADR says what the rates measure, at what grain and from what.

## Decisions

### The core computes the rates and shows them to everyone

They are a signal of deliverability, not of usage, so they are not in the Usage snapshot
([[0009-usage-metering-and-operator-holds]]). The core also warns on them, the same in every install
([[0273-the-deliverability-warning-is-the-cores-and-staff-see-who-to-look-at]]), and holds a Broadcast for its own hard
bounces ([[0269-a-broadcast-that-bounces-too-much-is-held-until-a-person-continues-it]]). Freezing a Workspace on a rate
is an Edition's ([[0026-operator-console-and-abuse-detector]]): a sender with an install of their own does not police
themself.

### Complaint rate = complaints / delivered

Mailbox providers define it over delivered mail and expect it under 0.3%. Over `sent` it reads low, and most of all for
the senders who bounce much, whom it must catch. Both sides count only mail to the Mailbox providers that report
complaints ([[0185-the-complaint-rate-counts-mail-to-providers-that-report-complaints]]).

### Bounce rate = hard bounces / sent

A soft bounce is temporary and says nothing about the list; a run of them suppresses the Destination
([[0186-a-run-of-soft-bounces-suppresses-a-destination]]) and still counts in no rate. A Sender rejection is not about
the address, so it is a figure of its own beside the rate
([[0267-a-rejection-of-the-sender-is-its-own-bounce-and-suppresses-no-one]]).

### The grain is a Workspace's Sending domain

Mailbox providers attribute reputation to the domain that signs with DKIM, which is the Sending domain
([[0010-sending-domains-native-dkim]]). An average over the Workspace would hide one bad domain behind a
good one.

Reputation is isolated by several Sending domains, never by dividing a Workspace: it stays the sole tenant, also within an
Organization ([[0411-every-workspace-belongs-to-an-organization]]).

### A flow rate, by each Event's own time

Complaints and bounces arrive after the send, sometimes by days. Each Event counts by its own `occurred_at` in the
window, and is never linked back to its send. The rate is always current and reacts to a spike at once. Feedback on old
mail is counted against new mail, which matters only while the volume changes sharply.

### A triple, never a bare number

A rate is always given as `(numerator, denominator, rate)`, and shown beside its denominator ("50% of 2"). It is undefined
when the denominator is zero; the Complaint rate also below its volume floor (ADR 0185).

### A Test send is in no rate, on either side

It has no `message.sent` Event, so its bounce would count over mail it is no part of, and testing must move no figure.

### A live query over the Events

The rates monitor health: recent and cheap matters, and an unchangeable record, as the Usage snapshot is, does not. There
is no table of their own. `reputation.Module.Rates` is the one place that counts. A daily rollup kept by a periodic job
can replace the query without changing a meaning, once the volume asks for it.

## Considered options

- **Complaints over raw `sent`**: lenient exactly where it must not be.
- **Complaints over `sent − hard bounces`**, a stand-in for delivered. We did this and dropped it: the Delivery notice is
  recorded now ([[0053-delivery-and-engagement-events-cover-every-send]]), and the two counts were of different mail.
- **One rate per Workspace**: hides a bad domain, and the provider judges the domain.
- **Sub-accounts to isolate reputation**: several Sending domains already do it, and a tenant within a tenant is a large
  concern of its own.
- **A rate per cohort of sends**: more exact, and slower to react.
- **A rollup updated by each Event**: one hot row per domain and day, contended by the largest senders.
- **The rates in the Usage snapshot**: they are not usage, and every install needs them.

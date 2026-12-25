---
status: accepted
build: done
---

# A refusal a store says no time for is new only when the store said otherwise before

Amends [[0154-consent-observations-apply-in-the-order-they-occurred]] and
[[0339-a-business-event-is-about-one-person-and-creates-a-contact-as-a-claim]].

## Context

A store's customer import and its reconciliation report that a customer unsubscribed from marketing, and some
services say no time for it. The app dated such a report to the moment it read it, so a person who subscribed here
afterwards was opted out again whenever their record there changed.

Nothing the app kept could tell a repeat from a new refusal. The Unsubscribe is deleted when the person returns, the
stamp keeps only when the last observation occurred, and a store that says a person subscribed again leaves no trace
when a stronger Confirmation already stands. An event receipt is consumed once and pruned after 30 days.

## Decision

- **The consent stamp of an email address's `everything` source keeps the stores that last said it refuses**, one
  entry for each Provider and account. It outlives the Unsubscribe and needs no Contact.
- **A refusal that says no time, from a store already kept, changes nothing.** One from a store not kept counts, and
  so does every refusal that says its time, which the order of observations decides (ADR 0154).
- **A store that no longer says the person refuses is removed**, whether it says they subscribed or says nothing, so its
  next refusal counts again. Many services never report a subscription.
- **A time later than the app's clock counts as now**, not as no time.
- **An Erasure keeps the stores only together with the opt-out.** Without it, the next refusal of any store counts.

Being opted out is the safe side: whatever cannot be told counts as a new refusal.

## Considered options

- **Ignoring every undated refusal after a return.** It would lose a new refusal made in the store.
- **An event receipt per store and address.** It ends after 30 days, after which the person would be opted out again.
- **A table of its own.** A second row for each address, with its own erasure, for what one column of the stamp holds.

## Consequences

- A store's refusal made again between two reads, with no read of the subscription in between, is not seen: the app
  has no way to know of it.

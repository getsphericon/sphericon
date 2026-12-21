---
status: accepted
build: [3463]
---

# A Business event is about one person and creates a Contact as a claim

Amends [[0294-direct-business-events-and-imports-share-a-connection]] and
[[0336-data-sources-receive-events-independently-of-imports]].

## Context

Data sources accept events from any service that produces them: stores, support desks, billing
and CRMs. Today a store's order never creates a Contact: it attaches to an existing Contact by
email or stays without one until an Identify. For a support desk or a billing system that rule
loses almost every occurrence, since most of the people they report on never passed through the
tracker or the API. The same services also report occurrences of things that are not a person,
such as a company's deal or an account's subscription.

## Decision

- **One person.** A Business event is about one person. An adapter maps an occurrence of an
  account, a company or a deal that names no one person to an ignored outcome with its reason. It
  does not spread such an occurrence over the people of the account: which of them it concerns is
  not the adapter's to decide. Accounts and companies are a separate future decision.
- **A Contact for someone new.** A live Business event that names a person by email or subject_id
  the Workspace does not know creates a Contact, with the Contact source `data_source` and no
  consent. Orders follow the same rule. No marketing reaches that Contact until a Confirmation
  or another consent rule allows it.
- **A claim.** The Identify of a Business event is a claim, never proven, whatever the signature.
  The signature proves that the service sent the delivery, not that the address in it belongs to
  the person: anyone can open a ticket with someone else's email. It finds or creates the Contact,
  gives it only what it lacks and changes no alias key. A proven Identify stays with a server-only
  Event source input and an Identity token (ADR 0300).
- **No Contact from history.** A Backfill creates no Contact. A past occurrence of someone the
  Workspace does not know is ignored. People arrive through a customers Import stream, whose
  fields the Member selects, as a store's customer import does today.

## Considered options

- Keep the order rule for every Business event: the Event stays without a Contact. Rejected:
  Segments and Automations would never see most tickets and invoices.
- Proven trust for a signed delivery. Rejected: a ticket carrying another Contact's subject_id
  and a new email would replace that Contact's address.
- Let the adapter declare which fields its service verifies. Deferred until a service needs it.
- Create Contacts from a Backfill too, or let the Member choose at import. Rejected: years of
  history would add people nobody has heard from for a long time, and importing people already has
  its own explicit stream.

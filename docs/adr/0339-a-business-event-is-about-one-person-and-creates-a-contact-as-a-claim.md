---
status: accepted
build: [3463]
---

# A Business event is about one person and creates a Contact as a claim

> **Amended by [[0428-marketing-email-goes-only-to-a-verified-address]]:** marketing email to a Data source's Contact needs a Verified
> address beside the Confirmation.

> **Amended by [[0399-what-a-stream-reads-after-its-connection-is-live-and-a-phone-names-a-person]]:** an international phone names
> a person too, and a stream's Events are live from its first import on.

> **Amended by [[0384-a-refusal-a-store-says-no-time-for-is-new-only-when-the-store-said-otherwise-before]]:**
> a refusal a store says no time for
> opts out only when the store did not say so before.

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
  consent. Orders follow the same rule.
- **No marketing email without a recorded consent.** A Contact whose Contact source is
  `data_source` gets marketing email only once it has a Confirmation of any provenance, even when
  the Workspace uses single opt-in: an address a service collected for a ticket, an invoice or a
  CRM record was not given for marketing. A store's own record that the customer subscribed, or a
  consent answer a source reports under ADR 0343, is an `imported` Confirmation. No Confirmation
  request goes out on its own: asking someone who never consented is itself unsolicited mail.
  Transactional messages are not affected.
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
- Let a Contact from a Data source receive marketing email under single opt-in, as Contacts from
  the tracker or the API do. Rejected: the person gave the address for something else. Platforms
  that create such people as not marketable until a consent is recorded were followed, not those
  that mail them by default.
- A Workspace setting that treats purchasers as subscribed (a soft opt-in). Rejected: a source
  cannot vouch for the sale, the similar products and the opt-out the law ties it to. A store
  passes its own subscription state, and a customer who relies on a soft opt-in imports that
  consent through the API or a CSV import.
- Create Contacts from a Backfill too, or let the Member choose at import. Rejected: years of
  history would add people nobody has heard from for a long time, and importing people already has
  its own explicit stream.

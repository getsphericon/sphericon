---
build: [3463]
---

# A Business event is about one person and creates a Contact as a claim

Builds on [[0294-direct-business-events-and-imports-share-a-connection]] and
[[0336-data-sources-receive-events-independently-of-imports]].

## Context

Data sources accept events from any service that produces them: stores, support desks, billing
and CRMs. If an occurrence only attached to an existing Contact, a support desk or a billing system
would lose almost every one of theirs, since most of the people they report on never passed through the
tracker or the API. The same services also report occurrences of things that are not a person,
such as a company's deal or an account's subscription.

## Decision

- **One person.** A Business event is about one person. An adapter maps an occurrence of an
  account, a company or a deal that names no one person to an ignored outcome with its reason. It
  does not spread such an occurrence over the people of the account: which of them it concerns is
  not the adapter's to decide. Accounts and companies are a separate future decision.
- **A Contact for someone new.** A live Business event that names a person by email, subject_id or international
  phone the Workspace does not know creates a Contact, with the Contact source `data_source` and no
  consent. Orders follow the same rule. What a reconciled stream reads is live from the start of its first import on
  ([[0399-what-a-stream-reads-after-its-connection-is-live-and-a-phone-names-a-person]]).
- **No marketing email without a recorded consent.** A Contact whose Contact source is `data_source` gets marketing
  email only once it has a Confirmation of any provenance, whatever the Workspace asks of others, and beside it a
  Verified address where the Workspace asks for one ([[0428-marketing-email-goes-only-to-a-verified-address]]): an
  address a service collected for a ticket, an invoice or a CRM record was not given for marketing. A store's own
  record that the customer subscribed, or a consent answer a source reports under ADR 0343, is an `imported`
  Confirmation. A store's record that they refuse, with no time said, opts out only when the store did not say so
  before ([[0384-a-refusal-a-store-says-no-time-for-is-new-only-when-the-store-said-otherwise-before]]). No
  Confirmation request goes out on its own: asking someone who never consented is itself unsolicited mail.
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

- Attach a Business event to a known Contact only, and else keep it without one. We did this for a store's orders and
  dropped it: Segments and Automations would never see most tickets and invoices.
- Proven trust for a signed delivery. Rejected: a ticket carrying another Contact's subject_id
  and a new email would replace that Contact's address.
- Let the adapter declare which fields its service verifies. Deferred until a service needs it.
- Let a Contact from a Data source receive marketing email without a Confirmation, as Contacts from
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

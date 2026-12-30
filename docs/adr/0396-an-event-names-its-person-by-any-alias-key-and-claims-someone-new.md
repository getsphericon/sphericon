---
build: done
---

# An Event names its person by any alias key and claims someone new

Amends [[0002-unified-contact-identity]] (an Event only attached to an existing Contact) and builds what
[[0344-the-external-api-finishes-resource-routing]] says of `POST /events`: a Contact an Event creates
is a claim without consent.

## Context

`POST /events` required a `subjectId`, and an Event of a person the Workspace did not know was
answered `accepted`, recorded without a Contact and never linked to one later. An integrator that
sent Events before Contacts lost them for Segments and Automations and was not told. One that knows
a person only by email or phone, as a form or a billing system does, had to invent a `subjectId`.

The other doors already did otherwise: a Business event ([[0339-a-business-event-is-about-one-person-and-creates-a-contact-as-a-claim]])
and a Track of an Event source ([[0236-a-customer-data-platform-forwards-through-an-event-source-of-its-own]])
create the Contact of someone new.

## Decision

- **Any alias key names the person.** An Event carries `subjectId`, `email` or `phone`, at least one.
  The first that names a Contact, in that order, is the one it attaches to. An Event with none fails.
- **An Event changes nothing on a Contact it finds.** A key the Contact lacks is not filled:
  `POST /contacts/batch` is the write that vouches for a person's keys (ADR 0265).
- **A live Event of someone new creates the Contact**, in the transaction that records the Event, with
  the keys the Event carries. A repeat of an accepted Event creates none.
- **The Contact is a claim without consent**, as one a Business event creates: its Contact source is
  `data_source`, so it gets no marketing email until it has a Confirmation of any provenance, beside the Verified address
  a Workspace may ask for ([[0428-marketing-email-goes-only-to-a-verified-address]]). The consent the customer collected is recorded with the Contact in
  `POST /contacts/batch` or through `POST /confirmations`.
- **A key that cannot be used is left out when another names the person**: an email at a domain that
  cannot receive mail (ADR 0117) and a phone that is no international number. When it is the only
  key, a live Event fails and says why, since it would be recorded of nobody.
- **A Backfill creates no Contact**, as in ADR 0339. History is loaded after the Contacts it is about, and
  an Event of someone unknown is recorded without one, whatever its keys.

## Considered options

- **Keep the Event without a Contact and link it when the Contact appears.** The Event would reach
  Segments late and Automations never, and a link by email is what ADR 0002 left behind.
- **Refuse an Event of an unknown person.** Honest, but every integrator would write the same upsert
  before the first Event of each person.
- **The Contact source `api`.** Marketing email asks no Confirmation of such a Contact, so it would make a person mailable because they did
  something, which nobody consented to by doing it.
- **Fill the missing keys of the Contact found.** An Event says what happened; one with a mistyped
  email would then change who a person is.

## Consequences

An address or a user id sent by mistake now makes a Contact, which an integrator sees in the
Contacts list where before it was an Event without a person. `events:write` creates Contacts, though
it cannot read, edit or erase one.

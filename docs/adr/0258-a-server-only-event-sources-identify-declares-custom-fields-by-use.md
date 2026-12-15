---
status: accepted
build: [2693, 2696, 2697, 2699]
---

# A server-only Event source's Identify declares Custom fields by use

> **Amended by [[0265-the-customers-server-replaces-a-contacts-email-and-phone-and-its-opt-outs-follow-them]]:**
> its Identify replaces the email and phone of a Contact it finds by its `subjectId`.

> Amends [[0236-a-customer-data-platform-forwards-through-an-event-source-of-its-own]]: an Identify
> through a server-only Event source declares the Custom fields it names, and an Identify's traits
> are its `traits`, else its `context.traits`. Leaves
> [[0171-an-identify-through-the-collect-key-is-a-claim-until-the-customers-server-proves-it]]
> as it is: the tracker declares no Custom field, proven or not.

## Context

ADR 0236 made an Identify through an Event source drop every trait of a Custom field the Workspace
has not defined, as the tracker does (ADR 0171), even when the Event source is declared server-only.
ADR 0171's reason is that the Identity token proves who, not what: a signed-in person holds a valid
token for themselves and sends traits from the browser, so letting them declare fields would let any
user of the site write the Workspace's schema. A server-only Event source has no such gap: the whole
message, traits included, comes from the customer's servers, as an external API call does, and the
API declares Custom fields by use (ADR 0006).

RudderStack's SDKs (Ruby, JS v1.1 and v3) send an Identify's traits in `context.traits` and no
top-level `traits`; Segment sends them in `traits`. ADR 0236 read only `traits`, so every RudderStack
Identify created a Contact with its `userId` alone.

## Decision

- **Who and what are two questions.** Whether an Identify is proven (an Identity token, or a
  server-only Event source) decides alias keys, core attributes and the Visitor's move. Whether its
  content comes from the customer's servers (the API, an import, a server-only Event source)
  decides whether it may declare a Custom field. The contacts module answers both from what its
  caller says of the sender; no caller picks known fields itself.
- **An Identify through a server-only Event source declares Custom fields by use**, as the API
  does. One through an Event source that is not server-only, and every Identify of the tracker,
  write only Custom fields the Workspace has defined and drop the rest.
- **An Identify's traits are its `traits` when that is a non-empty object, else its
  `context.traits`.** The two are never merged key by key: a browser SDK's `context.traits` is the
  traits it has stored from earlier calls, and a merge would assert two snapshots of different
  times as one. This is the precedence RudderStack's own destinations use. A `track` still reads
  only the email of `context.traits`, and only when it creates the Contact: a `track` asserts no
  attribute.

## Considered options

- **Every proven Identify declares by use.** Rejected: the Identity token signs the alias keys, not
  the traits, so a signed-in visitor could declare fields.
- **No Identify ever declares, fields defined first** (as Intercom and HubSpot require). Rejected:
  it contradicts declared-by-use (ADR 0006) for the one Identify whose content is as trusted as the
  API's, and a server-side integration would need a Custom field defined for each trait by hand.

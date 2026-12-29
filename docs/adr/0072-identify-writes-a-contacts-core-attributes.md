---
status: accepted
---

# Identify writes a Contact's core attributes

> **Amended by [[0265-the-customers-server-replaces-a-contacts-email-and-phone-and-its-opt-outs-follow-them]]:**
> an assertion of the customer's server (a server-only Event source, a proven Identify, the batch
> upsert) replaces the email and phone of a Contact it finds by its `subjectId`; every other write
> still only fills an alias key.

> **Amended by [[0171-an-identify-through-the-collect-key-is-a-claim-until-the-customers-server-proves-it]]:**
> an Identify without an Identity token only fills: on a Contact that exists it writes only the core
> attributes it has no value of. A proven Identify writes them as below.

A Contact's core attributes are the ones sphericon itself reads (its time zone, its country) and the
ones most marketing platforms model as standard (Segment's reserved traits, Braze's standard
attributes): first and last name, time zone, country, locale, birthday, city and avatar. Everything
else is a Custom field (ADR 0006). Before this, Identify put every trait into Custom fields, so a
tracker sending `firstName` or `country` made a Custom field that shadowed the core attribute of the
same name: the duplicate ADR 0006 exists to prevent. The external API's upsert filled a core
attribute only when the Contact had none.

## Decisions

- **A trait named after a core attribute writes that attribute.** The names are the contract's
  camelCase ones (`firstName`, `timeZone`, `country`, `locale`, `birthday`, `city`, `avatar`), the
  names Segment reserves where it has one. No Custom field may take one of those keys, from any
  source. A `first_name` trait is an ordinary Custom field: one spelling is reserved, not every
  spelling someone might type.
- **An asserted value overwrites.** Identify and the external API's upsert both replace a core
  attribute with the value they are given, as Segment, Braze and HubSpot do; `null` clears it and an
  absent key keeps it, the JSON Merge Patch rule of an update. One rule for both doors: a name that
  changes through the tracker and not through the API could not be explained.
- **Alias keys are not overwritten.** `subjectId`, `email` and `phone` still only fill a Contact that
  has none (ADR 0002): they resolve identity and are unique per Workspace, so overwriting them would
  move a Contact's identity or collide with another Contact's. As traits they are ignored.
- **An invalid value is dropped, not refused.** A trait that is no valid value of its attribute (an
  unknown time zone, `USA` as a country, a photo URL that is not https) is not stored, and the rest of
  the Identify succeeds: it comes from a visitor's browser, and refusing it would lose the binding of
  the Visitor to its Contact over one bad value. It never becomes a Custom field either. Live Events names each
  one on the accepted attempt, with the value sent and what was expected.
- **A Business event delivery names what was left out.** Its claim of a person, an Identify's or the
  one a Track or an order creates a Contact by, drops the same values, and so a phone that cannot be
  read when another alias key names the person (ADR 0356). A `phone` trait that is not text, such as a
  number, is left out the same way: without a `+` and a country code it names nobody for certain.
  The accepted operation carries their names,
  `phone` among them, and never their values: a settled delivery holds none of what arrived, and the
  names are a closed set, so no text of the sender gets into them.
- **A Sync run does not name it.** A run keeps counts and its last skipped record, and an Event whose
  person lost a trait was recorded, not skipped.
- **An Event source's Identify names a phone that is not text.** It leaves such a `phone` trait out as
  a Business event's claim does, stores the rest, and Live Events names the phone on the accepted
  attempt. A text that is no phone still refuses the Identify, as does a `phone` that is its only key
  and is not text.
- **What the browser infers only fills.** The tracker sends the browser's time zone and language
  with an Identify. They set the Contact's time zone and locale only while it has none, and a trait
  of the same attribute wins: the browser is a guess, the customer's trait an assertion, and a laptop
  on a trip must not reset the time zone an operator set.
- **A photo is shown from its own URL.** The app loads the `https` URL in the operator's browser, with
  the Contact's initials while it has none or it fails to load. No proxy hides the operator's address
  from the image host: an image request carries little, and a proxy is infrastructure of its own.

## Considered options

- **Fill only, as the upsert did.** Rejected: every platform the customers come from overwrites, and
  a fill-only attribute can never be corrected from the source system.
- **Reserve both camelCase and snake_case.** Rejected as more rules than the problem needs; the
  contract has one spelling.

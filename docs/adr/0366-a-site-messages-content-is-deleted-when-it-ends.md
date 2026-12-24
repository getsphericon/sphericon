---
status: accepted
build: [3822, 3827, 3828, 3833, 3837, 3838]
---

# A Site message's content is deleted when it ends, and its record stays

Amends [[0021-gdpr-erasure-and-export]] (the Data export holds the content of live Site messages, and an
opt-out on `site` goes with its Contact),
[[0322-a-site-message-keeps-one-state-for-every-device-and-ends-for-good]] (what the stored content becomes)
and [[0323-a-site-message-is-shown-only-with-tracker-consent-and-measured-only-when-tracked]] (how long an
opt-out on `site` lasts).

## Context

A Site message waits on the server for its Contact, up to a year, and its content is fixed at the send
(ADR 0361). So, unlike every other Channel, its rendered content has to be stored: personal text, an offer,
a link. An Outbound message holds no rendered content, only an email's subject. What remains of it after the
message ends, after an Erasure and in a Data export is decided in getsphericon/sphericon#3052.

Products split on the content. SuprSend deletes it at its expiry, Novu and Iterable when the person removes
the item, Braze 30 days after a card is sent or removed; Courier keeps it a year and Knock without end. Many
show a team what one person received, for as long as their log is kept. At a deletion of the person some
delete the message and some redact it and keep the row. Of the products whose behavior could be told, most
lose an in-app opt-out with the person, so one created again starts opted in. Only Customer.io documents
message content in a person's export.

The law sets no period for the content. GDPR art. 5(1)(e) asks for one no longer than the purpose needs, and
art. 15(3) gives the person a copy of the personal data held; the EDPB (Guidelines 01/2022) adds that data
already deleted under a retention rule need not be provided. The ICO and the CNIL advise keeping a minimal
list of people who objected, and the ICO says that no law requires one. No source read asks a merchant to
keep a copy of an offer per recipient. Where the choices were open, this takes the simplest that some product
already makes.

## Decisions

- **The content is stored at the send, beside the Outbound message and not in it**: text, image, link and
  button, as rendered for this Contact. Nothing renders it again.
- **It is deleted when the message ends**, whatever ended it: an End event, a removal, an opt-out or a
  Suppression, a Cancel, a Deactivate, the Expiry. Nothing happens at the moment of an Expiry, so a job deletes
  that content within a day; no read returns it meanwhile. Closing the Display ends nothing and deletes nothing.
- **The title stays on the Outbound message until an Erasure**, as an email's subject does, so the history
  of a Contact can name the message. With it stay the source, Variant or Step, the state and its times, and
  the views and clicks of a tracked message. They have no age limit (ADR 0215): the content is no fact.
- **The team has no view of the content one person received.** The Contact's history shows the title, the
  source and the times, as on every other Channel.
- **A Data export holds what is stored when it is asked for**: the content of a live Site message, and the
  title, state and times of every one.
- **An Erasure anonymizes the record, as on every Channel** (ADR 0021): it ends the Contact's live Site
  messages, deletes their content, and clears the title and the Contact of all of them. State, times, views and clicks stay as
  anonymous rows, so reports do not change; where the Contact had refused Engagement tracking, its views and
  clicks go first (ADR 0120).
- **On `site` an opt-out, a Suppression and a tracking refusal go with the Contact at its Erasure.** They are
  keyed by the Contact, so after it they would refuse no one. A person who comes back is a new Contact and
  opts out again, from any Site message.

## Considered options

- **Render at each read.** The offer would change with the profile, against ADR 0361, and the triggering
  Event's data would have to be kept instead.
- **Keep the content 30 days after the end**, for a person who asks about an offer just gone. It is a second
  period to explain, for a case the campaign's own content mostly answers.
- **Keep the content until an Erasure.** Personal text kept with no purpose left.
- **Drop the title with the content.** The Contact's history would hold messages nobody can tell apart.
- **A screen that shows one person's content.** No other Channel has one, and it would go blank at the end;
  it can be added later.
- **Delete the record at an Erasure.** Past reports would change.
- **Keep a keyed hash of the erased person's identifiers and match new Contacts with it.** It would honor
  the opt-out after a re-import, as the ICO and the CNIL advise. It is a mechanism of its own for `site`,
  the hash is itself personal data, and it works only for a person who returns under the same identifier.

## Consequences

- A person erased and then imported again receives Site messages until they opt out again. The integration
  guide says so.
- A dispute over an ended offer is settled from the title, the times and the content of its Broadcast or
  Automation version; a value that only the rendered text held is gone.
- After an Erasure a token that names the person reads an empty Inbox (ADR 0321); a Display already on a
  screen stays until the page is left (ADR 0329). Links go on working, since a Site message's link points at
  its own address and the click is a write of its own.
- A Merge moves the live messages, content included, to the survivor, and the merged Contact's opt-outs are
  recorded on the survivor (ADR 0128), where they end what they cover (ADR 0323).
- The stored content is one more copy that an Erasure by address reaches: in a live message of a Contact who
  had the address before, the address is cut out and the message stays.

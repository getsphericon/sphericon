---
build: [2787, 2788, 2789, 4456]
---

# The customer's server replaces a Contact's email and phone, and its opt-outs follow them

> Builds on [[0072-identify-writes-a-contacts-core-attributes]] (when an alias key is overwritten),
> [[0171-an-identify-through-the-collect-key-is-a-claim-until-the-customers-server-proves-it]] (a proven Identify
> fills alias keys) and [[0258-a-server-only-event-sources-identify-declares-custom-fields-by-use]] (a server-only
> Event source's Identify is proven as the API's upsert is).

## Context

A person changes the address they sign in with on the customer's site, and the customer's server
tells sphericon. It can only say so through a write that finds the Contact by its `subjectId`: an
Identify through a server-only Event source, a proven Identify, or the external API's batch upsert.
Each of them only fills an alias key the Contact lacks (ADR 0072), so the Contact keeps the old
address and every message keeps going there. The one way to change it is `PATCH /contacts/{id}`,
which needs the Contact's id and an `If-Match` the customer's server does not hold, and nothing in
the Identify contract says so. An integration that sends the new address under another trait name
(`newEmail`) gets a Custom field of that name and the same old address.

ADR 0072 kept alias keys fill-only because overwriting a key would move a Contact's identity or
collide with another Contact's. A Contact found by its `subjectId` is anchored by that key: its
email and phone are facts about the person that the customer's server is entitled to correct, as it
corrects a name. The products compared look the person up by a stable id and write the email as an
ordinary attribute; a dedicated "old address, new address" field is one vendor's.

Every opt-out record is keyed by destination: an Unsubscribe, a Confirmation and a Suppression stay
with the address they were given for (ADR 0013, 0121). A Contact whose address changes, today through
`PATCH`, starts on the new address subscribed, with no Confirmation and no Suppression, so a person
who opted out of marketing receives it again.

## Decisions

- **An assertion of the customer's server replaces the email and phone of a Contact it finds by
  its `subjectId`.** The writes that carry one are an Identify through a server-only Event source, a
  proven Identify (the keys are the Identity token's, ADR 0171) and the external API's batch upsert.
  A Contact found by another key, or a write without a `subjectId`, still only fills. The
  `subjectId` itself is never replaced: it is the key the Contact was found by.
- **Every other write still only fills.** A claim, a form submit (ADR 0086) and a CSV import never
  replace an alias key: none of them is the customer's server vouching for the key.
- **The key is `email` and `phone`, nothing else.** A trait named `newEmail` stays an ordinary Custom
  field: the contract has one spelling of an attribute (ADR 0072).
- **An email or phone another Contact holds is left out, with a warning.** This holds both when
  filling a missing key and when replacing one. The first match by `subjectId`, email, then phone
  gets the rest of the write, including a free key. Neither Contact gains verification of a skipped
  email. The batch item carries `WarningKeysNameTwoContacts`, as a CSV import's row does (ADR 0138),
  and Live Events names each skipped key of an Identify. Refusing the message would lose it for
  good on an Event source's platform. A create and a deliberate `PATCH` still refuse a taken key.
- **`null` clears no alias key through these writes.** Only `PATCH` clears one (ADR 0002): a
  serialization slip in an integration must not leave a Contact without its address.
- **A Contact's Unsubscribes follow its address.** Whenever a Contact's email or phone changes to
  another value, by any write (`PATCH`, the editor, a replacement above), each Unsubscribe the old
  destination holds on that Channel is recorded for the new one too, with its Sending source, in the
  same transaction. An opt-out is the person's will, not the mailbox's. The old destination keeps
  its own. A Suppression does not follow: a bounce or a complaint is a fact of that mailbox. An email
  Confirmation follows, as `carried`; a phone's stays with its number, and the write warns
  ([[0274-an-email-confirmation-follows-the-person-to-a-new-address-and-a-phones-does-not]]).
  The carried opt-outs are recorded as one `contact.opt_outs_carried` Event per Channel, which is
  not an unsubscribe: no `<channel>.unsubscribed` is written, no unsubscribe figure counts it and no
  Automation starts on it.
- **No event says an alias key changed.** No consumer needs one yet.

## Considered options

- **A `newEmail` trait that renames the address.** Rejected: a second way to say one thing, and a
  vendor's spelling in the contract.
- **Refusing a write whose new address another Contact holds**, as a direct update does. Rejected
  for Identify: the Event source's platform would drop the whole message, its traits included.
- **Moving the address from the other Contact, or merging the two.** Rejected: ADR 0128 joins two
  Contacts only by a deliberate act.
- **Letting a proven Identify replace the keys only through a server-only Event source.** Rejected:
  an Identity token names the keys it proves, signed by the customer's server, so its email is the
  server's assertion as much as a server-only source's.
- **Carrying the whole consent state to the new address.** Rejected for the Suppression, a fact of the
  mailbox, and for a phone's Confirmation, which is given for one number.
- **Leaving the email Confirmation with the old address.** We decided this and dropped it: a subscribed person
  who changed their address stopped getting the mail they had asked for, and nobody was told (ADR 0274).

## Consequences

- An integration changes an address by sending the new one as `email` (or `phone`) beside the
  `subjectId`.
- A Contact moved onto an address with a Suppression or an Unsubscribe of its own inherits them: they
  are the address's.
- A new address is not a Verified address until the customer's server vouches for it in the write or the
  person confirms, and marketing email waits for that
  ([[0428-marketing-email-goes-only-to-a-verified-address]]).

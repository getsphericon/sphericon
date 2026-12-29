---
status: superseded in part by ADR 0101 (queued work is River jobs: the outbox rows and dead letters it purged no longer exist)
build: [3540]
---

# GDPR erasure and subject-access export: delete is erasure, Events are the one append-only exception

> **Amended by [[0417-a-warehouse-feed-writes-a-workspaces-data-into-the-customers-own-database]]:** Erasure
> reaches a Warehouse feed at its next pass.

> **Amended by [[0366-a-site-messages-content-is-deleted-when-it-ends]]:** the Data export holds the content of
> live Site messages, and a refusal on `site` goes with its Contact.

> **Amended by [[0347-an-analytics-store-answers-the-event-tests-of-a-condition]]:** Erasure reaches the
> Analytics store asynchronously, and its file is rewritten so the data leaves the disk within the month.

> **Amended by [[0283-the-contacts-of-a-segment-are-erased-by-hand]]:**
> the Contacts of a Segment are erased by hand in the console, each by the Erasure below.

> **Amended by [[0215-facts-are-never-deleted-by-age]]:** there are no evidentiary or analytical Events: Erasure is one of the three things that remove an Event.

> **Amended by [[0141-a-destinations-consent-history-is-read-from-its-evidentiary-events]]:**
> the lookup by address also lists the opt-outs, Suppressions and tracking denials that outlive an
> Erasure, matching a phone number by its hash.

Workspaces sending to the EU need Art. 17 erasure and Art. 15/20 export. Competitors split (Mailchimp
anonymizes reports, Klaviyo keeps a contact-info record, Customer.io suppresses hashed identifiers,
Segment propagates asynchronously); we pick the smallest mechanism consistent with ADR 0001 and the
Event model. Both are **AGPL core** (table-stakes for EU senders); retention policies (auto-purge,
data residency) are a separate backlog item. Age-based Event pruning is already core (ADR 0019); this ADR
adds the per-person path that ADR 0019's "evidentiary Events are never deleted" must yield to.

## Decisions

- **Delete is erasure.** One primitive, no soft variant that keeps PII. Single Contact only;
  accepts a contact id, an email or a phone number, or a `visitor_id` for an anonymous Visitor with no Contact.
  Workspace action (the Workspace is the controller): Site UI (owner/admin only, enforceable in core
  through `scopedWithRoleFor`) and External API with a new `contacts:erase` scope, separate from
  `contacts:write`; MCP inherits it (ADR 0016). This replaces the existing CRUD contact DELETE
  (and its `contacts:write` scope); there is no second delete path.
  The Site UI erases from a Contact's page and from the Workspace's **Privacy requests** section
  (owner/admin), which takes an address: a lookup first shows counts only (never content; "nothing
  held" is a valid lookup result, so it answers with zeros rather than a 404), then the same erasure
  module as the External API runs by it. Erase is offered for every email address and phone number (see the
  amendments below); a lookup after an Erasure shows just the kept opt-outs. The Contacts list has no
  delete action.
- **Events: the one exception to append-only, and to ADR 0019's "evidentiary Events are kept".**
  Customer-tracked Events of the Contact are deleted. Every reserved system Event is anonymized in
  place (`contact_id`, `visitor_id`, `email`, `phone`, `subject_id` and `properties` cleared, except the two non-personal keys the rates are computed
  from, `sendingDomain` and `bounceKind`, which are kept): the
  `email.*` family (`sent`, `opened`, `clicked`, `bounced`, `complained`, `unsubscribed`) so
  complaint/bounce rates (ADR 0011) and metering (ADR 0009) are unchanged, and `contact.created`.
  `marketing.confirmed` is deleted, not anonymized: it is consent proof for a person who is gone and
  carries IP and provenance. Suppression and Unsubscribe do not depend on the Events (ADR 0019), so
  the refusal stays honored. Events are found by `contact_id` and by the Contact's visitor ids
  (Identify stitches earlier anonymous Events onto the Contact, so `contact_id` already covers them).
- **What survives:** `Unsubscribe` and `Suppression` rows keep their plaintext `destination`
  (ADR 0001), `contact_id` cleared (on SMS the number's hash instead, see the amendment below). `Confirmation` is deleted (fails safe: re-confirmation).
  `OutboundMessage` / `BroadcastRecipient` lose their destination and `contact_id`; for a destination
  with no Contact (a transactional send), erasure by email anonymizes `OutboundMessage` rows by
  destination. Visitors, tags, field values and
  `AutomationRun`s are deleted. Queued and running work is left to its workers (see the amendment
  below); application logs carry no email/phone; backups are not rewritten (they age out; the rotation window is documented and a
  restore re-applies erasures).
- **Synchronous, one transaction** over the rows: the Contact's Automation runs go with its row,
  and a worker that sends about the Contact loads the Contact first, so a send of it after the
  Erasure finds it gone (see the amendment below).
  A message already handed to the provider is not recalled.
- **Proof without PII:** an immutable system Event `contact.erased` (Workspace, time, requester,
  identifier kind; stored with no email and no contact id) is the accountability record. Its
  webhook delivery additionally carries the Contact's `subject_id` (the customer's own id), or the
  sphericon contact id when there was none, so the customer can erase downstream copies; the
  identifier lives only in the delivered payload, never on the stored Event. No direct downstream
  integrations. In EE the Audit log additionally records the requester's delete.
- **Not blocked on re-creation.** A returning person (Identify, import) becomes a new Contact;
  eligibility still refuses mail through the surviving opt-outs. A tombstone would itself be PII.
- **Export:** one Contact, streamed JSON download, no job and no file storage. Contents: Contact,
  Custom fields, Tags, Visitors, Events, Unsubscribe/Suppression/Confirmation for its Destinations,
  `OutboundMessage` and `BroadcastRecipient` metadata; no rendered bodies. Readable by anyone with
  contact read access. The document is a typed model in the contract (`ContactExportDocument` and
  its members, declared once in `typespec/common/contact-export.tsp`), not the stored rows: each
  member is a goverter projection of its entity, so the ent JSON tags are never the public format.
  The contract answers `application/json` alone. ogen can only stream an `io.Reader` for a binary
  body, so the server is generated from a copy of the contract (`sdks/ogen-data-export.jq`) whose
  download is a binary body of a media range: the handler names `application/json` and streams the
  document, encoding each typed member as it reads keyset pages. A test checks that every stored
  column of a member has a DTO field or is named as deliberately left out, because goverter cannot
  notice a withheld column.

## Considered options

- **Hashing retained destinations** (Customer.io): rejected. Unsalted email hashes are reversible
  by guessing, so it is pseudonymization only, and it complicates the send-path lookup.
- **Blocking re-creation** (Customer.io, Mailchimp): rejected, see above.
- **Async regulations with status** (Segment): rejected until a real contact's volume demands it.
- **Mutating Events only by hard delete** (no `email.*` anonymization): rejected, it would move
  deliverability and usage numbers after every request.

## Amendment: a phone number leaves only its hash (SMS, #1032)

Erasing a Contact with a phone leaves nothing of its SMS life but the number's hash, the lowercase
hex SHA-256 of the E.164 number that the Erasure record already keeps as its phone hash:

- **SMS opt-outs and Suppressions** of the Contact, and those of its number that name no Contact (a
  STOP from a number before any Contact had it), keep refusing the number, but keyed by that hash
  instead of the number (`phone.Hash`). Every reader on sms matches a stored number or its hash: the
  eligibility layers (in SQL, for one Check and for an Audience alike), STOP, START and the Contact
  card. So a person imported again with the number stays opted out until a START lifts it, and a
  START lifts the hashed opt-out. A lifted Suppression of the number goes. Email keeps the plaintext
  address above; the hash is the exception the SMS spec asked for, and like the hashing rejected
  below it is pseudonymization only: phone numbers are few enough to enumerate, so the hash keeps
  the number out of the rows, not out of reach.
- **SMS Confirmations** of the number go with the Contact's, those that name no Contact included
  (recorded before any Contact had the number, by the API or a START), and so do their
  `sms.confirmed` Events.
- **SMS Outbound messages** lose their destination and the provider's reference (Twilio's SID,
  which names the number and the text in Twilio's log). A delivery report that arrives after the
  Erasure finds no message and records nothing. Every anonymized Event loses its source id, which may
  carry the SID of an SMS report or the address of an email notice. `sms.received` (the person's words) is deleted; `sms.sent`,
  `sms.delivered`, `sms.undelivered` and `sms.clicked` are anonymized like their email twins; the
  short links of the Contact's texts are deleted. A Test send's links name no message and carry
  sample data only, and a Test send keeps no number.
- **Queued work** that names only the number (a contact-less `sms.confirmed`, a STOP) is left to
  its workers like the rest (see the amendment below): its webhook deliveries go out.
- **Twilio's copy is not in sphericon's control.** sphericon does not delete messages in Twilio:
  Twilio's message log keeps the number and the text under the Workspace's own account, and the
  Workspace erases them there.

## Amendment: a failure names no one

What a failed Outbound message failed with stays after the Erasure, so it is written without the
person: no Destination, and no merge value a template could not render. A provider's refusal reaches
it as a diagnostic of the integration contract or a sentence of ours with the provider's error code,
never in the provider's words. The Erasure has nothing to clear there, and an attempt that fails after
the Erasure writes nothing back. The message names its Destination in its own column, which the
Erasure clears.

## Amendment: queued work is left to its workers

This replaces the amendment of #3406, which deleted the queued work that named the Contact and let
only running work finish. An Erasure no longer touches the job queue: it changes the rows in its one
transaction, and every job queued or running when it commits runs as it would have. What keeps a job
from acting on the erased person is the job itself:

- A worker that sends about a Contact, or queues a send about one, loads the Contact first and ends
  when it is gone: an Automation step or trigger, a Rule evaluation, the Webhook endpoints when they
  keep a delivery of an event that names the Contact, and Notice delivery both when it issues a Notify's Notice and when it
  sends one.
- A Broadcast recipient whose Contact is gone is closed unsent by its send job, so the Broadcast
  still settles.
- A message an earlier attempt left pending for a retry is failed by that retry, since no other job
  settles it. A Broadcast recipient with such a message is counted Failed instead of closed.
- A webhook delivery's job names a kept delivery, which holds the body. The Erasure deletes the kept
  deliveries that name the person (see the amendment below on an Erasure by address), and a job whose
  delivery is gone sends nothing. The delivery of an event that names only a Destination (a
  Suppression added or lifted, an SMS STOP) has no Contact to load: one not yet kept when the Erasure
  commits still goes out. The `contact.erased` delivery follows it.
- The args of a job keep the person's data until River cleans the job up: 24 hours after it
  completed or was cancelled, 30 days after it was discarded, which is the time to notice and retry
  it (ADR 0101). A backup keeps the data in the same way until it ages out.

Every such send goes to the Workspace itself, its own endpoint or its Members, and the Workspace is
the controller: nothing reaches a party it did not choose. GDPR asks for erasure without undue delay
and within a month, and asks neither for the queue to be emptied nor for in-flight work to stop.
Purging the queue made every job kind that names a person carry a purge of its own, and still left a
window open: for running work, and for events that name only a Destination. A check in the worker
covers queued and running work alike, needs no knowledge of the queue, and is where a new job kind
already looks for its row. Cancelling running jobs at the Erasure, re-checking the Contact at each
webhook attempt and shortening the retention of discarded jobs were rejected too: each would add a
mechanism to shorten a window this rule accepts.

## Amendment: an Erasure by address needs nothing to be found

An Erasure by email address or visitor id is always accepted: it runs its steps and succeeds, also
when they find nothing. Only a Contact id the Workspace does not have is not found. The lookup of a
Privacy request informs and decides nothing, and `contact.erased` records every Erasure, one that
found nothing included, since it records that the request was served.

- **The steps are the only list of what holds an address.** Deciding first whether an address may be
  erased needs a second list that has to match the steps, for no gain: GDPR asks for no such check.
  The cost is that a mistyped address is answered with success; the lookup shows its zeros.
- **An Event is found by the address it carries, whatever its action.** One that names no Contact is
  anonymized or deleted as a Contact's own would be. One that names a Contact who has since moved to
  another address stays that Contact's and loses the erased address, with whatever repeats it: a
  property, a link, the subject id. So do the copies of an Event that Contact's Enrollments and Rule
  Firings keep; both go on with what is left. An Event that carries the address nowhere but in a
  property or as the customer's own id of a person, with no email of its own, is not looked for, nor
  is what a customer or an Action wrote about that Contact in words of its own.
- **A kept webhook delivery whose body names the address goes**, whether it is about no Contact or
  about one who had the address before, as the erased Contact's own do ([[0345-a-webhook-endpoint-keeps-its-deliveries-and-redelivers]]). One
  kept already and still waiting to be sent is then not sent. An event published before the Erasure
  whose delivery is not kept yet still goes out, as the amendment above says of queued work, and its
  delivery leaves by age. The id of a delivery, which its attempts keep, holds a digest of the address
  where the app makes the id; an id the customer chose is kept as they chose it.
- **One test holds the steps complete.** It erases an address and searches every text and JSON column
  for it; only the refusals an Erasure keeps may hold it. The rows of a CSV import are searched by no
  Erasure and leave by age ([[0138-contacts-come-in-by-a-mapped-csv-import-and-leave-by-a-streamed-csv-export]]). A column that holds a digest is asserted
  apart, because the search cannot see it. A registry of the stores was rejected: it says what
  someone remembered to declare.

## Amendment: an Erasure takes a phone number

A person the Workspace knows only by a number, with no Contact, is erased by it. A Privacy request
names the person by one `address`, read as the lookup reads it: a value with an `@` is an email
address, any other a phone number with its country code, and one that is neither is refused. A number
follows the amendment above: it needs nothing to be found, and `contact.erased` records it with the
identifier kind `phone` and, as for a Contact with a phone, the number's hash.

- **A Contact that holds the number is erased whole**, as by its id. A number a Contact had before
  leaves that Contact and its Events, which lose the number.
- **The SMS Outbound messages to the number** lose the provider's reference and their short links
  whether they name no Contact, the erased one or another who had the number before.
- **The lookup counts for a number what it counts for an address**: the Contact, the Events, the
  delivery records and the unsettled Business event deliveries. A Captured message is of email alone.
- **A Data export stays by email address**: a Contact's own page exports one known by a number.

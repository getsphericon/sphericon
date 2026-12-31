---
build: [3540]
---

# GDPR erasure and subject-access export: delete is erasure, Events are the one append-only exception

Workspaces sending to the EU need Art. 17 erasure and Art. 15/20 export. Competitors split (Mailchimp
anonymizes reports, Klaviyo keeps a contact-info record, Customer.io suppresses hashed identifiers,
Segment propagates asynchronously); we pick the smallest mechanism consistent with ADR 0001 and the
Event model. Both are **core** (table-stakes for EU senders); data residency
is a separate backlog item. No Event is deleted by age (ADR 0215); this ADR adds the per-person path.

## Decisions

- **Delete is erasure.** One primitive, no soft variant that keeps PII. It accepts a contact id, an email address or
  a phone number, or a `visitor_id` for an anonymous Visitor with no Contact. It is a Workspace action (the
  Workspace is the controller): in the console for the Owner and the Admins, and on the external API under a scope
  of its own, `contacts:erase`, separate from `contacts:write`, which only an API token holds, never an Agent
  connection (ADR 0016). There is no second delete path.
- **From the console it starts in three places**: a Contact's page, the Workspace's **Privacy requests** section, which
  takes an address, and by hand for the Contacts of a Segment or of a selection of the Contacts list, each by the
  Erasure below ([[0283-the-contacts-of-a-segment-are-erased-by-hand]]). The external API and MCP erase one person at a
  time.
- **A Privacy request looks up first.** The lookup shows counts, never content, and the opt-outs, Suppressions and
  tracking refusals that outlive an Erasure
  ([[0141-a-destinations-consent-history-is-read-from-its-evidentiary-events]]). "Nothing
  held" is a valid result, so it answers with zeros rather than a 404. It counts for a number what it counts for an
  address: the Contact, the Events, the delivery records and the unsettled Business event deliveries; a Captured message
  is of email alone. It informs and decides nothing: Erase is offered whatever it found.
- **Events: an exception to append-only, and to "facts are never deleted" (ADR 0215).** Customer-tracked Events of
  the person are deleted. A System event the figures count is anonymized in place: it loses the Contact, the
  Visitor, the address, the number, the subject id, its source id and its properties, except the few non-personal
  ones the rates are computed from, such as `sendingDomain` and `bounceKind`. Deliveries, engagement, opt-outs,
  refusals and `contact.created` are among them, so complaint and bounce rates (ADR 0011) and metering (ADR 0009)
  are unchanged. The other System events are deleted: consent proof, which is for a person who is gone and carries
  IP and provenance, the person's own words (a received message, a submitted form), and the changes of their Contact
  and Enrollments. Each System event declares which it is
  ([[0301-the-contract-defines-each-system-event-and-where-it-can-be-used]]). Suppression and Unsubscribe do not
  depend on the Events, so the refusal stays honored. Events are found by `contact_id` and, of those that name no
  Contact, by the Contact's visitor ids (Identify stitches earlier anonymous Events onto the Contact, so `contact_id`
  already covers them). An Event that names another Contact, who used the browser before, stays that Contact's.
- **What survives:** `Unsubscribe` rows, active `Suppression` rows and Engagement tracking refusals (ADR 0120) keep
  their plaintext `destination` (ADR 0001) and lose the Contact; a number's keep its hash instead (below). On `site`
  they are keyed by the Contact, so they go with it ([[0366-a-site-messages-content-is-deleted-when-it-ends]]).
  Orders stay as Orders of no known Contact (ADR 0064). `OutboundMessage` / `BroadcastRecipient` lose their
  destination and the Contact; for a destination with no Contact (a transactional send), `OutboundMessage` rows are
  anonymized by destination.
- **What goes:** `Confirmation` (fails safe: re-confirmation), tracking grants, Visitors, Tags, field values,
  Enrollments, Rule Firings, and the Captured messages to the person's address. Application logs carry no
  email/phone; backups are not rewritten (they age out; the rotation window is documented and a restore re-applies
  erasures).
- **An unsettled Business event delivery loses the person** and keeps its Order
  ([[0337-erasure-removes-the-customer-from-an-unsettled-store-order-delivery]]).
- **Synchronous, one transaction** over the rows of the app. A copy outside them follows later: the Analytics store in a
  batch job, its file rewritten so the data leaves the disk within the month
  ([[0347-an-analytics-store-answers-the-event-tests-of-a-condition]]), and a Warehouse feed at its next pass
  ([[0417-a-warehouse-feed-writes-a-workspaces-data-into-the-customers-own-database]]).
  A message already handed to the provider is not recalled.
- **Proof without PII:** an immutable System event `contact.erased` (Workspace, time, requester,
  identifier kind; stored with no email and no contact id) is the accountability record. Its
  webhook delivery additionally carries the Contact's `subject_id` (the customer's own id), or the
  sphericon contact id when there was none, and digests of the address and the number, so the customer can erase
  downstream copies; these live only in the delivered payload, never on the stored Event. The Enterprise Audit log
  additionally records the requester's delete.
- **Not blocked on re-creation.** A returning person (Identify, import) becomes a new Contact;
  eligibility still refuses mail through the surviving opt-outs. A tombstone would itself be PII.

### An address or a number needs nothing to be found

An Erasure by email address, phone number or visitor id is always accepted: it runs its steps and succeeds, also
when they find nothing. Only a Contact id the Workspace does not have is not found. `contact.erased` records every
Erasure, one that found nothing included, since it records that the request was served.

- **A Privacy request names the person by one `address`**: a value with an `@` is an email address, any other a
  phone number with its country code, and one that is neither is refused. A Contact that holds it is erased whole,
  as by its id.
- **The steps are the only list of what holds an address.** Deciding first whether an address may be
  erased needs a second list that has to match the steps, for no gain: GDPR asks for no such check.
  The cost is that a mistyped address is answered with success; the lookup shows its zeros.
- **An Event is found by the address or number it carries, whatever its action.** One that names no Contact is
  anonymized or deleted as a Contact's own would be. One that names a Contact who has since moved to
  another address stays that Contact's and loses the erased address, with whatever repeats it: a
  property, a link, the subject id. So do the copies of an Event that Contact's Enrollments and Rule
  Firings keep; both go on with what is left. The sources found from its visits go in the same transaction, and a job
  finds them again. An Event that carries the address nowhere but in a
  property or as the customer's own id of a person, with no email of its own, is not looked for, nor
  is what a customer or an Action wrote about that Contact in words of its own.
- **A kept webhook delivery whose body names the address goes**, whether it is about no Contact or about one who had
  the address before, as the erased Contact's own do
  ([[0345-a-webhook-endpoint-keeps-its-deliveries-and-redelivers]]). One kept already and still waiting to be sent
  is then not sent. The id of a delivery, which its attempts keep, holds a digest of the address where the app makes
  the id; an id the customer chose is kept as they chose it.
- **One test holds the steps complete.** It erases an address and searches every text and JSON column for it; only
  the refusals an Erasure keeps may hold it. The rows of a CSV import are searched by no Erasure and leave by age
  ([[0138-contacts-come-in-by-a-mapped-csv-import-and-leave-by-a-streamed-csv-export]]). A column that holds a
  digest is asserted apart, because the search cannot see it. A registry of the stores was rejected: it says what
  someone remembered to declare.

### A phone number leaves only its hash

Nothing of the person's life on SMS stays but the number's hash, the lowercase hex SHA-256 of the E.164
number, which `contact.erased` delivers too:

- **Opt-outs, Suppressions and tracking refusals** of the Contact, and those of its number that name no Contact (a
  STOP from a number before any Contact had it), keep refusing the number, but keyed by that hash instead of the
  number, on WhatsApp as on SMS. Every reader matches a stored number or its hash: eligibility, STOP, START and the
  Contact card. So a person imported again with the number stays opted out until a START lifts it, and a START lifts
  the hashed opt-out. A lifted Suppression of the number goes. Email keeps the plaintext address above; the hash is
  the exception, and like the hashing rejected below it is pseudonymization only: phone numbers are few enough to
  enumerate, so the hash keeps the number out of the rows, not out of reach.
- **Confirmations** of the number go with the Contact's, those that name no Contact included
  (recorded before any Contact had the number, by the API or a START), and so does their consent proof.
- **SMS Outbound messages** lose their destination and the provider's reference (Twilio's SID, which names the
  number and the text in Twilio's log), whether they name no Contact, the erased one or another who had the number
  before. A delivery report that arrives after the Erasure finds no message and records nothing. An anonymized
  Event's source id goes because it may carry the SID of an SMS report or the address of an email notice. The short
  links of the person's messages are deleted. A Test send's links name no message and carry sample data only, and a
  Test send keeps no number.
- **Twilio's copy is not in sphericon's control.** sphericon does not delete messages in Twilio:
  Twilio's message log keeps the number and the text under the Workspace's own account, and the
  Workspace erases them there.

### A failure names no one

What a failed Outbound message failed with stays after the Erasure, so it is written without the
person: no Destination, and no merge value a template could not render. A provider's refusal reaches
it as a diagnostic of the integration contract or a sentence of ours with the provider's error code,
never in the provider's words. The Erasure has nothing to clear there, and an attempt that fails after
the Erasure writes nothing back. The message names its Destination in its own column, which the
Erasure clears.

### Queued work is left to its workers

An Erasure does not touch the job queue: every job queued or running when it commits runs as it would have. What keeps
a job from acting on the erased person is the job itself:

- A worker that sends about a Contact, or queues a send about one, loads the Contact first and ends
  when it is gone: an Automation step or trigger, a Rule evaluation, the Webhook endpoints when they
  keep a delivery of an event that names the Contact, and Notice delivery both when it issues a Notify's Notice and when it
  sends one.
- A Broadcast recipient whose Contact is gone is closed unsent by its send job, so the Broadcast
  still settles.
- A message an earlier attempt left pending for a retry is failed by that retry, since no other job
  settles it. A Broadcast recipient with such a message is counted Failed instead of closed.
- A webhook delivery's job names a kept delivery, which holds the body, and a job whose
  delivery is gone sends nothing. The delivery of an event that names only a Destination (a
  Suppression added or lifted, an SMS STOP) has no Contact to load: one not yet kept when the Erasure
  commits still goes out, and leaves by age. The `contact.erased` delivery follows it.
- The args of a job keep the person's data until River cleans the job up: 24 hours after it
  completed or was cancelled, 30 days after it was discarded, which is the time to notice and retry
  it (ADR 0101). A backup keeps the data in the same way until it ages out.

Every such send goes to the Workspace itself, its own endpoint or its Members, and the Workspace is
the controller: nothing reaches a party it did not choose. GDPR asks for erasure without undue delay
and within a month, and asks neither for the queue to be emptied nor for in-flight work to stop. A check in the worker
covers queued and running work alike, needs no knowledge of the queue, and is where a new job kind
already looks for its row.

### Export

- **One Contact, streamed JSON download, no job and no file storage.** Contents: Contact,
  Custom fields, Tags, Visitors, Events, Unsubscribe/Suppression/Confirmation for its Destinations,
  `OutboundMessage` and `BroadcastRecipient` metadata, and the content of its live Site messages (ADR 0366); no other
  rendered bodies. It needs the permission to export Contacts. It is asked for from a Contact's page or by email
  address; a Contact known only by a number is exported from its page.
- **Events are found as the Erasure finds them by Contact and Visitor:** by `contact_id` and, of those that name no
  Contact, by the Contact's visitor ids. An Event that names another Contact, who used the browser before, is that
  Contact's and is not in the export.
- **The document is a typed model in the contract**, not the stored rows, so the ent JSON tags are never the public
  format. The contract answers `application/json` alone. ogen can only stream an `io.Reader` for a binary body, so
  the server is generated from a copy of the contract whose download is a binary body, and streams the document as
  it reads it. A test checks that every stored column of a member has a DTO field or is named as deliberately left
  out, because goverter cannot notice a withheld column.

## Considered options

- **Hashing retained email addresses** (Customer.io): rejected. Unsalted email hashes are reversible
  by guessing, so it is pseudonymization only, and it complicates the send-path lookup.
- **Blocking re-creation** (Customer.io, Mailchimp): rejected, see above.
- **Async regulations with status** (Segment): rejected until a real contact's volume demands it.
- **Mutating Events only by hard delete** (no `email.*` anonymization): rejected, it would move
  deliverability and usage numbers after every request.
- **Deleting the queued work that names the Contact.** We did this and dropped it: it made every job kind that names a
  person carry a purge of its own, and still left a window open, for running work and for events that name only a
  Destination.
- **Cancelling running jobs at the Erasure, re-checking the Contact at each webhook attempt, a shorter retention of
  discarded jobs**: each would add a mechanism to shorten a window this rule accepts.

# sphericon

Customer data and marketing automation platform. The domain is workspace-scoped (multi-tenant): every
contact, event, segment, and tracking entity belongs to exactly one Workspace.

## Language

### Core

**Workspace**:
The tenant boundary. Every domain entity belongs to exactly one Workspace, and all
queries are scoped by it. Owns its own secret key for browser tracking (collect key).
Belongs to exactly one **Organization**.
_Avoid_: Account, tenant, project, organization (that is the group a Workspace belongs to)

**Organization**:
The group of Workspaces that one party runs. It holds no Contacts, content or settings of theirs, and
its Workspaces share none with each other: the tenant boundary stays the Workspace. On `saas` an
Organization Owner deletes one with no live Workspace and no Deletion block; what stays is a tombstone
with a blank name.
_Avoid_: Account, company, team, parent Workspace, sub-account

**Organization Owner**:
A User who governs an Organization. It gives no access to the data of its Workspaces by itself, but an
Organization Owner may make themself an Owner of any of them, which that Workspace's Audit log records.
_Avoid_: Owner (unqualified: that is the Role in a Workspace), organization admin, superuser

**Billing member**:
A User who opens an Organization's Billing page and nothing else of it: the role gives no list of its
people and no access to a Workspace.
_Avoid_: Finance, payer, Account manager

**Deletion block**:
A mark an outside service sets on an Organization under a key of its own, with a message and an
optional link: while it is there the Organization is not deleted. The app gives it no meaning.
_Avoid_: Staff hold (that freezes sending), lock

**Organization token**:
An Organization's own scoped bearer credential for managing its Workspaces and people through `/api` and
`/mcp`. It reads no Workspace's data and sends nothing.
_Avoid_: API token (that is a Workspace's), admin token, master key

**Organization audit log**:
An Organization's own append-only record of who changed its name, its Organization Owners and its
Billing members, its Organization tokens and agent connections, and its deletion. A change inside a Workspace, a
Deactivation included, stays in that Workspace's Audit log. Its Organization Owners read and export it where an
Edition gives an Audit log; an export is recorded in it.
_Avoid_: Audit log (unqualified: that is the Workspace's), Instance audit log

**Workspace name**:
The display title of a Workspace: free text (spaces, any case), changed at will by the Owner
and Admins. Not unique: two Workspaces, even of one User, may share a name.
_Avoid_: slug, handle (a Workspace has no human-readable address)

**Workspace id**:
The number that identifies a Workspace in its URLs and in the API. Assigned once at creation
and never changed; it is the only address a Workspace has.
_Avoid_: slug

**Revision**:
The number on the row of a resource a person edits (a Template, a Contact, a Segment, the Workspace's
settings, …) that every write of the row moves by one, except a write that changes nothing. State
that background work writes is kept beside the row, not in it. An edit names the revision it was made on, and is refused when the row
has moved past it: someone wrote it since it was read. A frontend write may name none, and then the
last write wins (ADR 0205); `/api`, MCP and an operation a review approved always name one. A revision
only guards edits: it never marks content a reader pinned, which is a version (of a Versioned
definition, or a **Segment version**).
_Avoid_: version

**Workspace summary**:
The read of a Workspace as its members and agents see it, built once for every surface: the
Workspace with its settings, the Holds on its sending, its **Send cap** with the sends of the last
24 hours, and the lengths a text message is written against (a short tracked link, the longest
SMS). A member reads it as their **Workspace view**.
_Avoid_: Workspace profile, overview (that is the dashboard page)

**Workspace view**:
A **Workspace summary** as one member sees it: with their Role and their Second factor grace,
which a strong session does not count down; the Permissions of the Role are added by the surface.
Every change a member makes to a Workspace from its screens (creating it, restoring it, changing
its settings) answers with the member's Workspace view.

**Contact**:
The single record for a person in a workspace — whether fully identified or still anonymous.
Anchored by a stable internal id, with email, phone, and subject_id (the customer's own user
id) as alias keys, each unique per workspace and any of which may be absent. Carries
Custom fields (typed, named attributes beyond the core fields) and owns the Visitors
(devices) seen as this person.
The thing Events attach to and the thing a campaign is sent to. Whether a message may be sent
is _derived_ (see Send-eligibility), never a stored status — so anonymous, un-consented
Contacts are harmless. There is no separate tracking "profile": this entity is both the
behavioral identity and the marketing audience member.
_Avoid_: Profile, tracking profile, lead, subscriber, user, recipient

**Created via**:
What a Contact was created through, how it first came to exist in the Workspace: created by hand
(`manual`), through the external API, the batch upsert included (`api`), by a **CSV import**
(`import`), identified by the tracker (`tracker`), by a **Form submit** (`onsite_form`), through an
**Event source** (`event_source`), by a **Business event** of a connected service or an Event the
external API records (`data_source`), or by the Instance as an **Internal Contact** (`instance`). An
Sender's ingest hook never creates a Contact. Set once at creation and never changed, even when the
same person later arrives through another door. A Contact that predates the field has none. Not a
**Sending source** (the unsubscribe scope).
_Avoid_: Source (where a person came from), origin, channel

**Internal Contact**:
A Contact through which the Instance records what one of its own Users did, referring to that User
exactly. Only the Instance makes the reference, and a Workspace holds at most one per User. It has
no subject_id, so it never meets a Contact the Workspace identifies itself. It is erased, as any
Contact is, before its User is deleted. On its way out: ADR 0231 now makes a User an ordinary **Contact** of the
**Activity Workspace**, and the term goes with the code.
_Avoid_: Activity contact, projection-owned Contact, system contact

**Contact locale**:
The language a Contact reads in, optionally with its region: `de`, `pt-BR`. A core attribute of the
Contact, not the language the **Instance** writes its own system text in.
_Avoid_: Language, lang

**Custom field**:
A workspace-defined, typed, named attribute on the Contact, beyond the core fields
(the alias keys, name, time zone, country, **Contact locale**, birthday, city, avatar). The one attribute concept — there is no separate,
schemaless "trait". An unknown key arriving through the API or an import is
_auto-created_ as a Custom field with an inferred type (declared-by-use), and so is one from an
Identify through a server-only **Event source input**. Other Identify calls drop unknown fields.
Each Custom field is a first-class, typed, renameable definition from the first sight, not an anonymous bag of
keys — so the Segment builder always has a real, governed field list to offer. Its key never
changes; a person may later change its name and its type (a **retype**), which reinterprets the stored
values and rewrites none of them. Core fields and Custom fields together are a Contact's attributes.
_Avoid_: Trait, property, attribute (unqualified), metadata

**Tag**:
A named, workspace-scoped label applied to Contacts — by hand, by import, by an Automation
step, or through the API. Carries presence only (a Contact has the Tag or does not), no type
and no value; that is what separates it from a Custom field. Auto-created on first use, like
a Custom field. Its name is matched without regard to case, Unicode form or surrounding space ("VIP" and
"vip" are one Tag, as are "Café" with a combining accent and without), and it keeps the name it was first written with. A Tag is an attribute, never a target set: "send to everyone tagged X" is
always a Segment with a has-Tag Condition, so Tag does not reintroduce the rejected List model.
_Avoid_: Label, list, group, category

**Visitor**:
An anonymous device/browser identity — a `visitor_id` cookie, unique per workspace, or the
`anonymousId` a customer data platform sends through an **Event source**, unique per Event source.
Resolves to a Contact once Identify establishes who it is; before that it may belong to no Contact.
One Contact owns many Visitors (the same person across devices). The tracker makes one only once it
has **Tracker consent**; an Event source's Visitor rests on the consent its platform checked. The same
text in two namespaces (`tracker`, `segment`, `rudderstack`) is two Visitors, so every surface that
shows a visitor id shows its namespace beside it, and an Erasure by visitor id names it.
_Avoid_: Tracking visitor, session, device, anonymous user

**Visit**:
A stretch of a person's activity on the customer's site, which starts with the page they enter on. A new
one starts after 30 minutes without activity, on an entry from another site and on an address with another
campaign than the visit's. Its start is the **System event** `visit.started`, which the tracker sends by
itself under **Tracker consent** and the server reads from an **Event source**'s pages. It keeps the origin and
path of the entry page and of the page before it, the `utm_*` parameters and the click IDs, and nothing else of
either address (ADR 0425).
_Avoid_: Session, page view (one page of a visit)

**Source**:
What brought a person to the customer's site: the kind of a **Visit**'s entry or of a lead left in an ad
platform's form (an ad, a search, a social network, an email, a **Broadcast** or an **Automation** of this Workspace, an AI
assistant, a referral or `direct`), with its campaign, its UTM parameters, its referrer and its time. A Contact has a
first Source, the earliest seen, and a last one, the latest that is not `direct`, or the latest `direct` one when there
is no other; both are found from its Events and nobody sets them. With no visit and no lead seen they are `unknown`,
which is not `direct`. An **Excluded referrer** and the Workspace's own sites are
never one (ADR 0425).
_Avoid_: Created via (how the record came to exist), origin, channel, attribution

**Link suffix**:
The query parameters a Member pastes into an **Ad platform**, which adds them to the address of each ad with the
campaign's ID in `utm_id` and its name in `utm_campaign`, so that a **Visit** from the ad is a paid **Source** of that
campaign. There is one for each of Google Ads, Meta Ads, Microsoft Advertising and TikTok Ads (ADR 0425).
_Avoid_: Tracking template, UTM builder, URL tags

**Excluded referrer**:
The host of a payment or sign-in page a person passes through and returns from, or of another site of the Workspace,
which is never a **Source**: one of the built-in list, one of the sites of its **Link identity tokens** or one it adds,
each with its subdomains.
_Avoid_: Ignored domain, unwanted referral

**Contact lock**:
The row lock on a Contact that every write about that Contact takes first and holds to the end of its
transaction: an Enrollment made or ended, a change of its Tags or Custom fields, its **Erasure**, a
**Merge** (both Contacts, the lower id first). Two such writes run one after the other, and each
reads what the other committed.
_Avoid_: Mutex, advisory lock

**Email case**:
The one form every stored email address is in (a User's, an Invitation's, a Contact's, a From, and
the Destinations of Suppressions and Unsubscribes): trimmed, lower-cased, and its domain in ASCII
(IDN as punycode), so one address is one row whatever form it was typed in, and its domain matches a
verified Sending domain. An `emailaddress.Address` is only made in it (ADR 0244).
_Avoid_: Case folding, normalization (unqualified)

**Link identity token**:
A signed token added to a link of a tracked message, when the Workspace has turned it on, for a
destination on one of the Workspace's listed sites: the tracker there reads it, removes it from the
address, and binds the anonymous Visitor to the recipient's Contact. It never moves a Visitor that
belongs to another Contact, carries no personal data, and is ignored 7 days after the message was sent.
_Avoid_: Magic link (that signs a person in), auto-login, click identity

**Tracker consent**:
The site's decision about whether a browser may be recognized and its activity tracked.
The Workspace supplies the default until the site gives a decision. While waiting (`pending`),
tracking pauses. Permission (`granted`) allows tracking. Refusal (`denied`) also clears local
tracking history. On-site forms can still collect a response in all three states; Site messages
show only with permission, and a refusal clears them from the page (ADR 0323).
**Engagement tracking consent** concerns activity on a message separately.
_Avoid_: Storage consent, cookie consent, tracking consent (it does not say which tracking), opt-in
(that is a Confirmation)

**Identify** (identity resolution):
The act of binding a Visitor to a Contact and asserting that Contact's alias keys
(subject_id / email / phone) and its core attributes. It stitches the Visitor's earlier anonymous
Events onto the Contact, so pre-identify behavior becomes visible to segmentation. The Orders that
the Events of an Event source's Visitor recorded with no Contact become the Contact's, their revenue
and credit unchanged. Through the
public collect key it is a **claim**: it finds or creates the Contact, gives one that exists only
what it lacks and no alias key, binds only a Visitor that is anonymous or already that Contact's,
and hands over no Binding. It is **proven** when its sender is: when it carries an **Identity
token**, or arrives through a server-only **Event source input**. A proven
Identify replaces the email and phone of a Contact it finds by its subject_id and fills the
other alias keys, overwrites core attributes and moves the Visitor with its Bindings.
_Avoid_: Alias, merge, reconcile

**Identity token**:
A token the customer's server signs with the Workspace's **Identity secret** and its site hands to
the tracker, naming the alias keys of the person signed in and expiring within a day. It turns an
Identify from a claim into a proven one, and may say that the email it names is a
**Verified address**; one that does not verify refuses the call. It is also the
only thing that lets a browser read its Contact's **Inbox** and Site messages.
_Avoid_: User hash, identity verification, JWT (the format, not the thing)

**Identity secret**:
The Workspace's secret its server signs **Identity tokens** with, generated by sphericon when an
Owner or Admin asks for it and replaced at once when regenerated. The counterpart of the collect key,
which is public.
_Avoid_: Signing key, identity verification secret, Messenger secret

**Merge** (Contact merge):
A Member with the **Permission** `contacts:merge` chooses which of two Contacts stays, the
**survivor**, and which conflicting keys to keep. The survivor takes missing values, Tags,
history, Enrollments and consent facts from the other Contact, which is deleted. Dropped keys
resolve nothing. Opt-outs follow the person to the kept Destination. A **Merge** is previewed,
recorded as `contact.merged` and irreversible.
_Avoid_: Dedupe, combine, link, Identify (that binds a Visitor)

**Visitor identification**:
One **Identify** carried out whole, in one transaction: the Contact upserted by its alias keys, the
Visitor bound to it, the Visitor's anonymous Events stitched onto the Contact and, when it is proven,
the Visitor's Bindings handed to the Contact.
_Avoid_: Alias, merge, reconcile

**Event**:
An append-only record that something happened (an `action`, optional properties, at a time).
What happened never changes: its action, its time and whether it was a Backfill, Machine
engagement or written through an Agent connection without `mcp:send` are fixed when it is recorded. Who it was about may: it is attached to a Contact by
**stable identity resolved at ingest** — not by email — and carries denormalized identity
snapshot fields for debugging; **Identify** later stitches an anonymous Event onto its Contact,
and **Erasure** strips the identity and the personal data from the Events it keeps. The link is a
nullable foreign key that is set to null when the Contact is deleted: an Event outlives the
mutable Contact. **System events** and customer actions share the same history.
_Avoid_: Activity, log entry, signal

**System event**:
An Event that sphericon itself records under a reserved action. For example, `message.clicked`
identifies a click and its properties identify the Channel and the message.
_Avoid_: Predefined event, built-in event, reserved event

**System event catalogue**:
The set of System events, their properties and the uses permitted for each action and Channel.
An occurrence can be ineligible for a particular use, for example a click by software.
_Avoid_: Event log, list of recently seen actions

**Event log**:
A Workspace's Events as they are recorded and read: a customer's Events enter it through the API,
attached to the Contact its alias keys name, a live one of someone new creating that Contact as a
claim without consent, and the app and the API list it, filter it and name its distinct actions. Append-only like the Events it holds.
Not the **Audit log**, which records changes to the Workspace.
_Avoid_: Event stream, activity feed

**Live Events**:
A Workspace's live view of recent incoming customer Events and Identify calls, used to debug tracking.
It includes attempts the Workspace received before the view was opened and shows why an attempt was rejected.
Each attempt records its call (`event`, `identify`, `group` or `alias`) apart from its action: the action is the
Event's and empty for any other call.

**Recent activity**:
A report of each Contact's most recent recognized human action on the selected Report day,
with the action and the time it occurred. Identify attributes earlier anonymous actions
to the Contact on the days they occurred.

**Event recording**:
A customer's Events entering the **Event log** through the API: each is attached to an existing
Contact by stable identity, an order Event's properties are checked, and the batch is recorded in
one transaction, or each Event in one of its own. A **Backfill** needs a time that has passed (and,
through the API, a client event id, so that a load of history can be sent again), and a live Event
older than the live window is refused as history.
_Avoid_: Event submission, track call

**Data source**:
A way of the customer's own for data to enter a Workspace: website or app tracking, their backend, the
HTTP API, a form or a CSV import. A store, a CRM or another outside service that supplies data is an
**Integration** (ADR 0422).
_Avoid_: Integration (that is an outside service), source (alone)

**Event source**:
The **Integration** with one customer data platform, such as Segment or RudderStack, which forwards
Events and Identify calls to a Workspace. It is connected by Keys, not through a **Connection**. Its **Event source inputs** share Visitor
identity and history, which survive a change of setup or disconnection.
_Avoid_: connector, webhook (unqualified), Data source (that is the customer's own)

**Event source input**:
A named feed into an **Event source** with its own Keys, trust setting, message IDs and activity.
For example, Website and Backend can identify the same Visitor, but only a server-only input
can make a forwarded Identify proven.
_Avoid_: Connection (an account authorization), destination (the platform's term)

**Quiet Event source input**:
An enabled **Event source input** with a valid Key whose last delivery was at least 24 hours
and at most seven days ago. It appears in **Needs attention** with the Automations it left quiet
even when other inputs of the same Event source are receiving data.
_Avoid_: Silent source (silent is a Backfill's word), stale source, dead source, unhealthy source

**Import**:
Bringing records from a Workspace's earlier system into the Workspace, repeatably: sending the
same record again changes nothing. Contacts and Events are imported differently; Events are always a
**Backfill**, Contacts of the API's batch upsert when its caller says so.
_Avoid_: Migration, sync

**Backfill**:
An **Import** of what an earlier system holds, loaded as history: Events that happened before the
Workspace came to sphericon, recorded with the time they really happened, and Contacts whose
**Contact intake** the API's caller marks as one. An Event an **Event source** receives after the live
window is one too. To segmentation a backfilled Event, or one a backfilled Contact records, is an
ordinary Event; to Automations and webhooks it is history and never a trigger. By default a Workspace
runs one of the API's backfill batches at a time.
_Avoid_: Historical import, replay, silent event

**Contact intake**:
The **Import** of Contacts, through the API's batch upsert or a **CSV import**: each row upserts its
Contact in a transaction of its own, filling its keys and adding its Tags, never clearing a value,
and, when it carries the evidence of email or SMS consent given outside sphericon, records that
Destination's imported **Confirmation** in that same transaction, at the time the evidence states or
else now; a CSV import may also record the old platform's opt-outs and Suppressions. A batch of the
API is one `contact.import` Audit entry, a CSV import's whole job another. A row
that brings an email address new to the Workspace at a domain that cannot receive mail is refused;
a disposable or role address is stored with a warning (ADR 0117), and so is one that looks like a
typo of a big mailbox domain, with the suggested address (ADR 0238).
_Avoid_: Sync, bulk create

**CSV import**:
A Contact intake from a file a Member holding `contacts:import` uploads in the app: its columns
mapped to keys, attributes, Custom fields, Tags, consent and refusal columns (the old platform's
opt-outs and bounces, by the cell values the Member lists, each with the time it may state), each
file of addresses saying which are **Verified addresses**, by a column or by the Member's one answer
for the file, and never taking one back; each
text read in the format the Member chooses; it does not run until every column is mapped or set to be
skipped. It is previewed with the opt-outs it would record, then run as
a job whose refused rows can be downloaded for a week; the file is deleted when it ends. A blank
cell changes nothing, and a value its field cannot read is dropped, not the row. Like a Backfill it
starts nothing (no Automation, Rule, exit, wait or Webhook) unless the Member asks it to; its
refusals still act as any refusal does.
_Avoid_: Upload, bulk create, migration

**CSV export**:
A streamed download of a Segment's Contacts, of the ones selected in the Contacts list, or of all,
with the columns a Member chooses, each **Channel state** among them, so a Workspace that leaves takes its refusals with it. Its headers are a CSV import's own, so a file it writes
imports into another Workspace as it is. Distinct from a Data export (one Contact).
_Avoid_: Backup, dump

**Erasure**:
Removing a Contact's personal data at the Workspace's request (GDPR Art. 17). It is what deleting
a Contact _is_ — there is no softer delete that keeps personal data. The Contact, its Visitors,
Custom field values, Tags and Confirmation are removed, as are its customer-tracked Events and the Captured messages sent to its Destinations or naming them as a visible copy or a reply address; the
reserved `email.*` Events and delivery records stay as anonymous rows, so deliverability and
metering counts do not change. Its Orders and their financial history stay as Orders of no known Contact (ADR 0064), so revenue
does not change either, and a **Business event delivery** not yet settled that names it loses the person but keeps its order (ADR 0337); they keep the shop's `order_id`, which a later refund matches. What survives
of the person is the minimum that keeps the refusal honored: the
Unsubscribe rows, the active Suppression rows and the `denied` Engagement tracking consents for
its Destinations (lifted ones refuse nothing and go); on SMS they keep only the phone number's hash, which still refuses the number, and
nothing else of the number stays (sphericon does not delete the texts in Twilio's own log); on site all
three go, since they are keyed by the Contact itself (ADR 0366). A person with no
Contact is erased by their email address or phone number. It
leaves a PII-free `contact.erased`
Event, stored without any Contact reference (its webhook delivery carries the customer's own
subject_id so downstream copies can be erased). A person who later reappears (Identify, import) is a new Contact and
is not blocked; surviving opt-outs still apply to them. The Workspace is the controller and sphericon
the processor, so Erasure is a Workspace action, never a data-subject self-service form. An Owner or
Admin may also erase many at once by a **Bulk erasure**. A request
names a person by address, so the Workspace's owners and admins can also start it from an address
(a **Privacy request**), even when no Contact holds that address any more: then what else carries the
address is removed or anonymized. An address a Contact no longer uses is erased the same way, and that
Contact stays. A Privacy request starts with a lookup that shows counts,
never content (Captured messages are counted too), and lists the opt-outs, active Suppressions and
Engagement tracking refusals that still stand for the address (ADR 0141); a phone number is looked
up by its hash too and never shown back. "Nothing held" is a valid result (zeros, not a not-found), and so is
an Erasure of an address nothing holds.
_Avoid_: Anonymization (that is only what happens to the delivery rows), forget, purge (purge is
bulk retention policy, a separate concern)

**Bulk erasure**:
The job by which an Owner or Admin erases by hand every Contact of a Segment, or the ones selected in the
Contacts list, each by an **Erasure** of its own (ADR 0283). The person confirms it by typing how many Contacts it
takes; those are fixed then, and one who left the Segment since is kept. One runs in a Workspace at a time, in
the frontend only, and a person may stop it: who is erased stays erased. There is no schedule.
_Avoid_: Segment erasure (it may be of a selection), purge, bulk delete

**Data export** (subject access):
A machine-readable bundle of everything held about one Contact (GDPR Art. 15/20): the Contact,
its attributes, Tags, Visitors, Events, opt-outs and delivery metadata, and the content of its
**Site messages** that have not Ended. Rendered bodies of other messages are not in it.
_Avoid_: Backup, dump, contact export (that is the **CSV export**)

**Retention**:
How long a row is kept before it is deleted by age. Facts have none: an Event, an Outbound message,
a Skipped entry, a Firing or a Suppression is never deleted by age, so a Segment condition, a
Trigger and every report read the whole history. An Erasure deletes or anonymises what names its
Contact, a refusal of engagement tracking deletes the Contact's past opens and clicks, and the
deletion of a Workspace removes its rows. With the
Enterprise feature a Workspace sets how long its **Audit log** keeps an Audit entry, which is
otherwise never deleted. Working rows that record no fact end by age (an unverified User, a Test
inbox's Captured messages, a receipt of a redelivered fact).
_Avoid_: TTL, expiry (a Site message's **Expiry** ends it and deletes nothing), purge, archive,
analytical or evidentiary Event (every Event is kept)

**Condition**:
A tree of tests (a combinator over nested groups) on a Contact's fields, custom fields, Tags, first and
last **Source** and past Events; when a Rule, a **Branch** or a **Wait for event** evaluates it, on the properties of
the Event that triggered the Rule or the Enrollment, or that the wait awaits; and in a Branch alone,
on whether the Enrollment's own messages were opened or clicked. A test of engagement (an open, a
click) is unknown for a Destination that is not tracked; a Segment or a Rule reads an unknown result
as no match, and a Branch routes it. Evaluated live against current data, never materialized. One
shared grammar: a Segment is a named Condition, a Rule holds one, each path of a Branch one, a
Wait for event may hold one, and an **Event matcher**'s filter is one made of property tests only.
A test of past Events may filter the Events it counts the same way, a message's Events also by the
Broadcast or Automation that sent it and the link clicked; it counts only the Events still kept. A
Branch or a Wait for event may also test the Event an earlier Wait for event arrived on. Each place a
Condition is used admits its own kinds of test, and a test of properties names whose they are.
_Avoid_: Filter, query, predicate, rule (a Rule is something else)

**Leaf**:
An entry of a **Condition** that tests one thing: a Contact attribute, the birthday, a Tag, Telegram
or SMS reachability, the **Engagement tracking consent** of a Channel, a Custom field, a count of
past Events, or a **Property test**. The place a Condition is used decides which leaves it admits: a
Segment's admits no Property test, a Rule's does.
_Avoid_: Rule (a Rule is something else), field, criterion

**Typed test**:
What a **Leaf** asks of the value it reads, typed by that value: text, number, moment, within the
last days, or presence. A test holds only the operators its type takes, so a text operator on a
number is no test at all. On a Custom field the field's type types the test; a missing value, a
null and a value its type does not read fail every test, and a negated group holds for them.
_Avoid_: Operator (one of a test's ways to compare), condition type

**Property test**:
A **Leaf** that tests one property of an Event, naming whose Event it is (its subject: in a Rule,
the triggering Event) and the property's key apart, so a key holding a dot is one key. A test of a list
holds when one element passes the whole filter it carries.
_Avoid_: Trigger field, prefixed key

**Segment**:
A named, reusable Condition: "which contacts match these conditions", the one targeting
primitive. Membership is never materialized and shifts as data changes. There is no other
segment kind; a segment is always a Condition. Its Condition is kept in **Segment versions**; its name
is a label, and a rename does not change what any use reaches.
_Avoid_: List, group, filter, snapshot, and "audience" as a name (it stays prose for who a Broadcast reaches)

**Segment version**:
One immutable state of a Segment's Condition, numbered within the Segment; every edit of the
Condition makes the next one, a rename or an archive none. A use pins one when it is armed (a
Broadcast at Schedule; a Broadcast series or an On-site form at Publish) and a
draft follows the latest. A Segment is not a Versioned definition: it has no draft and no Publish.
_Avoid_: Revision (that guards edits), copy, snapshot

**Analytics store**:
An optional second database of an Instance that holds a copy of its Events and Orders, on which the
Contacts that pass each Event or Order test of a Condition are found and Segments are counted. It
answers as of a point in the Events it has received; the whole Condition, and whether a Contact may be
sent to, are always decided in the Instance's own database. It holds no Segment membership. An
Enterprise feature.
_Avoid_: Warehouse, OLAP store, membership store, audience store

**Rule**:
A workspace-scoped, stateless reaction: when any of its **Trigger events** is recorded for a
Contact and the Rule's Condition holds for that Contact and Event, its Actions run at once, in
order. No delay, no Enrollment and no message to a Contact; those belong to an Automation. Fires on every
matching Event, only going forward, and at most once per Event (a **Firing** records what ran).
An Event with no Contact, a machine Event, an Event caused by a Rule's own Action, and an Event
written through an Agent connection without `mcp:send` (which enrolls no one either) trigger no Rule. Actions: apply Tag, remove Tag, **Set field**, HTTP call, **Enroll** in an Automation,
**Notify** and **Record opt-out**, the same as an Automation's Steps of those kinds. What it does is
its live **Rule version**; an edit writes a draft, and only **Publish** makes it live.
_Avoid_: Workflow, flow, hook, automation (an Automation is sequential and stateful)

**Order**:
One purchase a Workspace's shop reported from its server through order Events (the external API, an
Event source or a Connection, never the tracker), identified by its `order_id` within
its originating system and stable store or account when the sender names them. An Order records its
purchase amount before refunds, currency, refunds, cancellation and its lines (the products of its
latest Completed or Updated Event). A Connection reports an order as it stands, and what is new of it
is recorded as those same Events (ADR 0386). A deal won in a CRM is an Order too when its Connection counts
won deals: each time it is won is one, and leaving Won cancels it (ADR 0426). A Condition tests a Contact's Orders: how many, how much, how
recent, and which products. It holds no catalogue or payment state.
_Avoid_: Purchase, transaction, sale

**Business event delivery**:
One verified delivery a service sent through a **Connection**: its **Business events** in the order
received, or a **Notification reference** to them. While it waits or has failed it holds what arrived;
once it is applied, ignored, refused as invalid, discarded or found in Conflict it holds none of it, and
30 days after it settles it is deleted. The **Order** or the **Event** is the fact; the delivery is how it
arrived.
_Avoid_: Store order delivery, order event, webhook, inbound delivery

**Revenue**:
The net amount of Orders in one currency: each Order's total minus its refunds, a floor of zero per
Order, and a cancelled Order counting nothing; late facts can refine past days. A report sums it in
the Workspace's reporting currency, a Condition in the currency it names.
**Attributed revenue** is the part credited to a Broadcast or an Automation.
**Captured revenue** is the net Revenue in the Reporting currency of Orders placed within the current
Attribution window after a Contact's last Form submit of an On-site form before each Order. New and known
Contacts count alike. Each form counts an Order once, on that submit's day, version and device. Another
form can count it too, and the message's Attributed revenue is unchanged.
_Avoid_: Sales, turnover, GMV

**Revenue per recipient**:
A Broadcast's or an Automation's attributed **Revenue** over the tracked messages it was credited
from: per message, not per Contact, and always the same messages on both sides (a period's figure is
the revenue of the messages sent in it). Untracked messages count in neither, nor does a message
whose tracking was withdrawn: the credit of one a default withdrew stays in the attributed revenue
and leaves this figure.
_Avoid_: Revenue per email, revenue per person, revenue per send, RPE

**Reporting currency**:
The one currency in which a Workspace's revenue is summed: the currency of the first Order
the Workspace records, unless the Owner or an Admin chooses another. An Order in another currency is kept
but counted in no sum.
_Avoid_: Base currency, default currency

**Attribution window**:
How long after a Contact clicks a message of a Broadcast or an Automation, on any Channel, an Order
of that Contact is credited to it. The Workspace edits it; 5 days until set. The last click inside
it wins whatever its Channel, and an open, a read or a delivery credits nothing.
_Avoid_: Lookback, conversion window

**Result**:
An Event the Workspace counts as what its messages are for, such as a started trial: a name and an **Event matcher** in
the Workspace's one **Results list**, which every report reads. Its **Result credit** goes to the message of the Contact's
last human click on any Channel inside the **Attribution window**, as an Order's does. Not the **Goal event**, which ends an
Enrollment, nor a **Form result**, the last step of a Quiz. An Outbound message has an outcome, not a Result.
_Avoid_: Conversion, goal (an Automation's), KPI

### Send-eligibility

Whether a message on channel C from sending source S may reach destination D is decided in
layers — never by a single flag on the Contact: (1) (C, D) in Suppression → never; (2) (C, D)
unsubscribed from _everything_ → never; (3) (C, D) unsubscribed from S → never; (4) the Contact is in the Workspace's **Control group** → never;
(5) (C, D) has no Confirmation where one is required → never; (6) on email, D is not a **Verified address** while the
Workspace requires one → never (these two positive layers are evaluated last, so the negatives always dominate);
(7) otherwise, send. A Confirmation is always required on SMS and
WhatsApp, and on email for a Contact created via `data_source`; on Telegram and web push
the Binding is the opt-in (the person started the bot or allowed notifications), and on mobile
push the external push service holds it; on `site` none is required. The rule has a mode, named by the message: a marketing
message meets every layer with its Sending source; a Transactional message (email only) skips
layers 2–6 (it still respects Suppression's hard bounces); a confirmation email meets Suppression
and _everything_ when the Workspace asked for it, and Suppression only when the person did (see
**Confirmation request**); a **Preference page** fresh link meets Suppression and, on Telegram, a
**Channel stop**. Consent is per-channel: an email opt-out never silences SMS.

**Channel state**:
A Destination's standing on its Channel as a Broadcast meets it: may receive, needs confirmation,
not verified (email only), opted out (of everything or of all Broadcasts), suppressed, or none when the Contact has no Destination
there. It is the first layer of Send-eligibility that blocks a Broadcast, so an address that left only
an Automation may receive; its opt-outs per Sending source are listed beside it, never folded into it.
The Contact's page, the Contacts list, a Segment and the CSV export read the same one.
_Avoid_: Subscription status, reachability, consent status

**Control group**:
A share of a Workspace's Contacts, chosen by a hash and turned on by the Workspace, that receives no
marketing message on any Channel (Transactional messages and those the person asked for still go), so
that Orders and **Results** can be compared between it and everyone else to measure what the marketing adds. A reset
starts a new period.
_Avoid_: Holdout (the group of one test), global holdout, suppression list

**Channel**:
The medium a message travels by. Each Channel has its own Destinations, consent and Message
content. The app sends through `email`, `sms` and `telegram`. The design also covers four
Channels the app cannot yet send through. WhatsApp (`whatsapp`) has its own consent even when
it shares a phone number with SMS. Web push (`web_push`) reaches a browser and mobile push
(`mobile_push`) reaches an app. Site (`site`) reaches a known Contact on the customer's own
website (ADR 0320).
_Avoid_: Medium, transport, provider (that is what a Sender sends through), messenger (names
Telegram and WhatsApp together, which are two Channels)

**Destination**:
The channel-specific address a message is sent to: the Contact's email on email, its phone number
(always in international form) on SMS and on WhatsApp (where the **WhatsApp user id** is a second key
of it), its subject_id on mobile push, the Contact itself on site (no address), and a
**Binding** on Telegram and web push (there the hash of the browser's push endpoint). Suppression and Unsubscribe are keyed by
(channel, destination); a Contact may have several (its email, its phone, its Bindings).
_Avoid_: Address (unqualified), recipient, endpoint

**WhatsApp user id**:
The id WhatsApp gives a person for one business portfolio, carried by every webhook, sometimes without
the phone number: a second key of the WhatsApp Destination, which stays the number. Learned whenever a
webhook carries both, and moved to the new number when the person changes number, while consent stays
with the number it was given for. A stop that carries only the id applies to the number once the key is
known. Nothing is sent to a person known only by it.
_Avoid_: BSUID (Meta's abbreviation), Binding, WhatsApp username (a name the person shows, not the id)

**Sender-bound Destination**:
A Destination that only the Sender it was obtained through can reach: a Telegram chat (only
the bot the person wrote to), a web push subscription (signed for one key), a mobile push user (the
Contact's subject_id in one app, reached through an external push service). A message to it goes
through that Sender and no other. An email address, or a phone number on SMS or WhatsApp, is
not bound: any Sender of its Channel reaches it.
_Avoid_: Integration-bound Destination, Sender-scoped address, bot subscriber

**Binding**:
The record that one Sender can reach one Destination, and whose it is: the Contact or the
Visitor a Telegram start token was issued to; on web push the Contact an **Identity token** proves
when the browser reports its push subscription, or else the reporting Visitor. It is made only by
what comes in from the channel (a `/start` carrying a token sphericon issued, a push subscription
reported by the tracker), never asserted through the API, and the latest one wins: a chat bound
again moves to its new owner. A web push report without a token never takes a Binding from a
Contact; the site's sign-out (the tracker's `reset`) releases it to the browser's new Visitor. It is unique per (Sender, Destination); it keeps the chat id apart from the
Destination (the Telegram user id) and when the current owner got it. A Contact is reached through its own
Bindings only; a Visitor's reaches nobody until a proven **Identify** hands it to the Contact.
Whatever gives a Binding to a Contact records `telegram.bound` or `web_push.bound` for it, and
whatever takes it from a Contact records `telegram.unbound` or `web_push.unbound` for that one; the
same Contact binding again records nothing. Losing a Binding is a record that starts, ends or fires
nothing: `telegram.unbound` says by its `via` whether the chat `moved` to another Contact or is
`gone`, found by a send or reported by Telegram (ADR 0301).
_Avoid_: Subscription (a rejected concept), endpoint, device, channel identity

**Site message**:
An Outbound message on the `site` Channel: one message to a known Contact, shown on the customer's
own website as a **Display**, an **Inbox item** or both, as its Message content says. Its
Destination is the Contact itself, and it is sent through the Workspace's one `site` Sender,
a Built-in provider. Its rendered content is stored beside it until it has **Ended** (ADR 0366). It has
no fields: collecting data is an On-site form's (ADR 0320).
_Avoid_: On-site message, in-app message, web message, banner, notification

**Presentation**:
A place a Site message is seen: its **Display** or its **Inbox item**. A Site message has one or
both, and each is measured on its own while the message counts once.
_Avoid_: Copy, format, placement (a **Placement** is an element the site names)

**Display** (of a Site message):
The Presentation of a Site message on a page of the customer's site, inline or over the page. It
returns on every visit, on any device, until the person closes or clicks it, or the message has
**Ended**; closing it leaves the message's Inbox item
(ADR 0322). It has an On-site form's Formats, shows where its **Page rules** match and shares the
page with On-site forms by one **On-site priority**; once on screen it stays until it is closed
(ADR 0328) or its message has Ended (ADR 0367).
_Avoid_: Popup, banner, in-app message; Display rules (an On-site form's)

**Inbox item**:
The Presentation of a Site message in its Contact's **Inbox**: unread until the person opens it, and
marked read or unread by the person at will; the Display does not change it. Following its link reads
it (ADR 0369) and ends the Display (ADR 0367). Removing it ends the message (ADR 0322).
_Avoid_: Card, feed item, notification; seen, archived, dismissed

**View** (of a Site message):
The first time a person sees one of its Presentations: half of the Display visible for a second, or the
Inbox item opened. Marking an item read is none. It is counted, tested and awaited, and starts nothing
(ADR 0363).
_Avoid_: Impression, seen, shown (a Display can show unseen), open (an email's)

**Expiry** (of a Site message):
When a Site message ends by time, an absolute moment or a period from its send, which every Site
message has (30 days until set, a year at most). It ends both Presentations at once.
_Avoid_: TTL, retention (a row's), deadline

**End event**:
An **Event matcher** a Site message names: the Contact's Event matching it, occurred after the
send, ends the message, read or not.
_Avoid_: Exit event (an Automation version's), recall, withdrawal trigger

**Ended** (Site message):
A Site message that shows nowhere any longer, on any device: its Expiry passed, an End event
matched, the person removed its Inbox item, an
opt-out or a Suppression came to cover it, or its source was stopped (its Broadcast cancelled, its
Automation deactivated, ADR 0361). Leaving an Automation does not end it.
It never comes back, and the person sees no history of ended ones. Its content is deleted; its title,
state and times stay (ADR 0366).
_Avoid_: Expired, recalled, archived, deleted

**Inbox**:
The list of one Contact's Site messages on the customer's own website, which the person returns
to on any device. The site renders it itself (ADR 0367), from the browser SDK (ADR 0369). Only a
browser that holds an **Identity token** naming the Contact reads it. Its count is the number of its
unread items that have not Ended. Not the Workspace's **Test inbox**.
_Avoid_: Notification center, message center, feed, Test inbox; badge count (say the Inbox's count)

**Suppression**:
The workspace's authoritative, (channel, destination)-keyed do-not-send registry for hard,
global facts: hard bounce, spam complaint, a **Soft bounce run**, and manual bans. On SMS a number the provider reports
reaches no handset (no mobile number, unknown) is suppressed as a bounce; an ambiguous failure (a
carrier filter, an unknown code) never is. Destination-centric (covers
destinations with no contact) and a compliance ratchet (bounce/complaint do not auto-clear).
Removing one is **lifting** it: the row stays with `lifted_at` and no longer blocks sends.
The send path's global hard floor, checked on every send.
_Avoid_: Blacklist, denylist, do-not-mail

**Sending source** (the unsubscribe scope):
The unit a Contact unsubscribes from. It is automatic: the source _is_ the sender, unless the
Workspace gathers several senders under a **Topic**, the one source it authors. Each Automation is its own scope (unsubscribing from one drip leaves the
others untouched); all Broadcasts, the issues of a **Broadcast series** included, share one scope
("broadcasts"); and a reserved _everything_
scope is the deliberate "leave entirely" opt-out (kept separate so a per-source unsubscribe
never silently loses the whole contact). A source only ever _subtracts_ opt-outs from a send
— it is never a target set ("send to everyone subscribed to source X" is the rejected List
model leaking back; targeting is always a Segment). The email's footer, written by its author (the
system adds the link when it is missing), carries one link, to the **Preference page** ("unsubscribe
or change your preferences"), where an Automation is shown by its **Public name**.
_Avoid_: List, mailing list, subscription group

**Topic**:
A subject of marketing a person can leave as a whole ("Promotions"), named for them by the Workspace: a
**Sending source** over the Automations, Broadcast series and Broadcasts that belong to it, at most one
Topic each and none by default. Leaving it stops all of them on that Channel, the ones added later too. A
person receives it until they leave it, and it is never an audience. It is archived, never deleted.
_Avoid_: Category, subscription type, list, tag

**Public name**:
The name the **Preference page** shows a person for an Automation they receive: written for that person, never the Workspace's own name for it, which the page never
publishes. An Automation that sends cannot be published without one.
_Avoid_: Display name (the sender's display name is the From name), label

**Unsubscribe** (the record):
A per-(workspace, channel, destination, Sending source) opt-out from marketing — keyed by
destination, not by Contact, so it survives contact deletion and re-import (the GDPR-erasure
case: the opt-out is the minimum data retained to honor the refusal; on SMS it keeps the number's
hash instead of the number once its Contact is erased; on site, where the Contact is the
destination, it goes with it). Only the person lifts it: from the
**Preference page** on email and for a Telegram or WhatsApp source (and on email an _everything_ opt-out by the
confirmation email's Confirm too), by START or `/start` in the Channel, or a web push
subscribe from the site's own button, for a Channel stop. A member and an agent only ever add one; an
API token adds one and may lift only an email opt-out that an API token recorded.
When a Contact's email or phone changes, the old destination's Unsubscribes are recorded for the
new one too: an opt-out is the person's. So is an email Confirmation, which follows as `carried`; a
phone's Confirmation and a Suppression stay with the old one, and the new email is not yet a **Verified address**.
Absence means subscribed — there is no positive subscription row and no "subscribed" flag on
the Contact. The default in-email link unsubscribes from the _sending source_ only;
"unsubscribe from everything" is a distinct, deliberate action. A bounce or complaint is not
an Unsubscribe; those are Suppression entries.
On every Channel the record keeps how the person stopped; on email that is the link of a message, a
mailbox provider's one-click button, a hand or an import.
On the other Channels an opt-out the person makes in the Channel itself — a STOP keyword, `/stop`
or a blocked bot, WhatsApp's stop, an unsubscribe button — has the `everything` scope of that
Channel, as the law and WhatsApp treat it; a source-scoped opt-out there is only a link to the
**Preference page** that the author put into the message. Its reversal (START, a resume, an unblocked
bot, a web push subscribe from the site's own button) lifts it.
On Telegram the Destination is the user's id, so one stop covers every bot of the Workspace, and it
is recorded with the `telegram.unsubscribed` System event, which carries that id: `/stop`, a STOP keyword (the core's list,
shared with SMS), a press on the message's unsubscribe button (a callback button with the fixed
payload `unsubscribe`, attributed to the Broadcast or Automation of the message when its provider
message id resolves to an Outbound message) and blocking the bot, which Telegram reports by an update
or by refusing a send. A `/start`, bare or with a token, and unblocking the bot lift it; a `/start`
or an unblock that lifts it and binds no chat anew records `telegram.resubscribed`, which carries the
user's id, for every Contact the user is Bound to, a `/start` that binds records `telegram.bound` (ADR 0211). A deactivated
user is no opt-out: the Binding goes (`telegram.unbound`). A stop from a Destination nobody is Bound to
is still kept, and records nothing else.
On WhatsApp, turning marketing messages off inside WhatsApp is such an opt-out, and turning them on
lifts only the Channel stop. START and UNSTOP also lift each earlier source opt-out. A stop carrying only the **WhatsApp user id** applies to the number once that key is known.
On SMS the Destination is the phone number in E.164, never the sender's, so changing the sender
reactivates nobody. Every SMS opt-out is Channel-wide: a text that is exactly a STOP keyword (from any
number, a Contact's or not; "please don't stop" is a reply), a send Twilio refuses with 21610 (the
number texted STOP to the sender there; the message is Skipped), the `{{ unsubscribe_url }}` link of a
text, and one recorded by hand. Each drops the number's SMS Confirmation. A text that is exactly START
or UNSTOP lifts it and records a Confirmation with provenance `keyword` (`sms.confirmed`). sphericon
answers neither. The row keeps how the person stopped (`via`: keyword, refused send, link, manual),
which the Contact card shows. A new opt-out of a Contact's number is recorded with the
`sms.unsubscribed` System event, which carries the `via` and the number and names the text's Broadcast
or Automation only when the person followed its link.
A repeated delivery of the same external fact does not apply that choice again, even after a
later START or UNSTOP. A new STOP after consent was restored is a new opt-out; another STOP while
the opt-out already stands creates no second change or attribution.
On email the opt-out is offered two ways with **identical scope**: the visible footer link and an RFC 8058
**one-click** `List-Unsubscribe` header (Broadcast + Automation only, never Transactional — see
ADR 0012), both carrying the same source-scoped token; a mailbox provider's one-click button never
reaches the `everything` scope. The endpoint is **method-split for safety**: `GET` renders the
**Preference page** and changes nothing, `POST` performs the opt-out — so link scanners and security
proxies that GET every email link cannot silently unsubscribe a live subscriber. An email
Unsubscribe keeps how the person stopped as well (`via`: `link` from the page the footer link leads
to, `one_click` from the header's request, `api` from the customer's server, `action` from a Rule or an Automation, `manual`, `imported`), which `email.unsubscribed` carries;
it is not personal data and outlives an Erasure with the row (ADR 0213).
_Avoid_: Opt-out flag, status

**Unsubscribe recording**:
Writing an **Unsubscribe** and withdrawing the **Confirmation** that an opt-out of everything
drops, from a message link or an API call.
Attribution to the Broadcast that provoked it follows separately, so its reported count may lag
behind the opt-out. Once accepted, that attribution survives the Contact's **Erasure** as anonymous
reporting data.
A stop read in the Channel itself (a STOP keyword, a blocked bot) is recorded where it is read.
_Avoid_: Unsubscription, opt-out flow

The **scope** of an unsubscribe (what the contact is opted out of) is distinct from its
**attribution** (which sent message provoked it). An unsubscribe from a Broadcast's received
message is attributed to that Broadcast, on any Channel, independently of its scope. Attribution
requires a link or button on that message: a standalone Channel stop and a provider's refusal of
a new send are not attributed to the Broadcast attempting that send.

**Preference page**:
The public page of one Destination on one Channel, reached from the unsubscribe link of a message:
the Sending sources it received from or is opted out of, `everything`, and its **Engagement
tracking consent**, and on email and Telegram a **Personal frequency cap**. From a marketing message, opting out of that message's source comes first.
Narrowing (an opt-out, a refusal) takes effect from any link however old. Only the person lifts a
refusal, and widening on the page takes a fresh proof of the address: a link from a message of the
last 7 days, or else a fresh link sent to it on email or Telegram (from an older link, a return from
`everything` on email is a **Confirmation request** the person makes). A return to a
source records `email.resubscribed`, `telegram.resubscribed` or `whatsapp.resubscribed`. WhatsApp
offers it only from a message sent in the last 7 days while no Channel stop stands. An older link
explains how to text START to return to every source. On SMS, WhatsApp,
Telegram and web push it shows a **Channel stop** and how to undo it in the Channel (on web push,
the site's own button); on SMS, WhatsApp and web push it sends no fresh link. On `site` every Display and
Inbox item links to it, and a verifying **Identity token** is the fresh proof. Sources appear by their **Public
name**, and the address is shown masked. It shows no other address of the Contact, sends no fresh
link to a suppressed address, and offers only narrowing once no Contact holds the Destination.
The customer's server may also get a link to the page of one email address, valid for 24 hours: it
names no message and no source, so nothing comes first, and it is never fresh proof, so every
return from it sends the fresh link to the address. It is no MCP tool.
_Avoid_: Preference center, subscription center, notification center, unsubscribe page,
confirmation page (a **Confirmation** is consent)

**Channel stop**:
An opt-out a person makes in the Channel itself: a STOP keyword, `/stop` or a blocked bot, an
unsubscribe button, a send the provider refuses because the number stopped it, or one recorded by
hand. It is an **Unsubscribe** with the `everything` scope of that Channel, and it drops the
Destination's **Confirmation** there (on WhatsApp the link in a message opens the **Preference page**,
where the person may also leave one Sending source, which is no Channel stop); its reversal (START, a resume, an unblocked bot) lifts it. On
web push, where the browser reports no block, the opt-out from a message's link or one recorded by
hand is a Channel stop, and a subscribe from the site's own button is its reversal.
On WhatsApp, START also lifts source opt-outs and records a Confirmation. The app's resume control
lifts the Channel stop alone and records no Confirmation.
_Avoid_: Opt-out flag, STOP handling

**Confirmation** (of consent):
The **positive** mirror of an Unsubscribe: a per-(workspace, channel, destination) consent fact,
recorded as a derived destination-keyed row (the fast eligibility gate) written alongside an
immutable **Event** of its Channel (the source of truth — GDPR Art. 7 "demonstrate
consent" proof, and a bus signal that can trigger a welcome Automation): `email.confirmed`
on email, `sms.confirmed` on SMS, `whatsapp.confirmed` on WhatsApp, so a trigger on one Channel's consent never starts what was
written for another's. It exists so double
opt-in can be modeled **without** reintroducing a subscription status: the truth is an event, not
a mutable flag. Required on SMS and WhatsApp always, and on email for a Contact a Data source brought
(see Send-eligibility). It says the person agreed, not that the address is theirs: that is a **Verified address**. Carries **provenance** — `double_opt_in` (clicked a
confirmation link, or returned from `everything` on the **Preference page** on fresh proof), `imported`
(asserted through the API or an import from the customer's server, with the consent wording, its source and the brand, by a customer who collected it, possibly through a verification service of their own) or `keyword` (a
START sent on the Channel, from an On-site form's prefilled link carrying a Start token too); the strongest provenance wins (`double_opt_in` > `keyword` > `imported` > `carried`, which a change of the Contact's email
brings to the new address and which triggers nothing): a weaker or equal one never replaces the one that stands. sphericon runs no SMS
confirmation flow of its own. Confirmed via a signed link whose endpoint
is method-split (`GET` = page, `POST` = confirm) — a scanner GET must never fabricate consent. An
`everything` unsubscribe invalidates the gate row (the event log keeps the history), so returning
after a full opt-out requires re-confirmation. Unlike an Unsubscribe it is **not** compliance-
required to survive erasure — losing it merely forces re-confirmation, which fails safe.
_Avoid_: Subscribed flag, subscription status, opt-in flag, double opt-in status

**Verified address**:
An email address of a Contact that was shown to belong to the person, or that somebody the Workspace trusts vouched
for: the person presses Confirm in the confirmation email, the customer's server or an import says so, a Data source
recorded the person's click, or an Owner or Admin vouches for the subscribers of one Connection. Every other address is not verified, whatever door
it came through. Marketing email goes only to a Verified address unless an Owner or Admin turns that
off for the Workspace: it is on in a new one. It says nothing about consent, which is a **Confirmation**. A new address of the
Contact starts out not verified. Becoming verified is the Event `email.verified`.
_Avoid_: Confirmed address, confirmed email, valid address; pending or unconfirmed contact

**Consent statement**:
An Owner's or Admin's one-time statement, made in the frontend, that the people the Workspace mails agreed
to receive its marketing. A `saas` Instance asks for it before marketing email is armed. It is about the Workspace's list as a whole: it records no **Confirmation**, and only
a person makes it.
_Avoid_: Consent confirmation, list verification, attestation

**Confirmation request**:
An ask for one confirmation email to a Contact's email address, whose link records a Confirmation
with provenance `double_opt_in` and makes the address a **Verified address** when the person follows it and presses Confirm. The Workspace asks
(a Member, the API, MCP), and an _everything_ opt-out refuses it; or the person asks (an On-site
form, an expired link's page, the Preference page's return from _everything_), and only Suppression stops it, so a person who
left everything comes back through it. Creating a Contact never makes one. An address receives at
most a few confirmation emails a day from a Workspace, whoever asks, counted with the Preference
page's fresh links.
_Avoid_: Opt-in email, verification email (that is the one a User gets for their own address)

**Engagement tracking consent**:
A per-(workspace, channel, destination) choice whether the opens and clicks of messages to that
Destination are recorded: `granted` or `denied`, one choice for opens and clicks together. Like a
Confirmation, its truth is an Event of its Channel (`email.engagement_tracking_granted`,
`email.engagement_tracking_denied`, and so on) with a derived row beside it. Where none is
recorded, the Workspace's **Engagement tracking default** decides. A message to a Destination that
is not tracked goes out without the open pixel and with its links as written, and nothing is
recorded of it later, even after an open or a click. A `denied` also withdraws the tracking of that
Destination's earlier messages and takes back the opens and clicks already recorded of them, with
the credit an Order took from such a click. Carries **provenance**: `page` (the person, on
the page a message to that Destination links to), `manual` (a member of the Workspace), `imported`
(the API or an import) or `onsite_form` (a checkbox of an On-site form, with the email consent of
the same filling). A `denied` applies from any of them; a standing `denied` gives way only to the
person's own `page` grant, never to a member, an import or a form. A `denied` survives **Erasure**, as an Unsubscribe
does; a `granted` does not.
_Avoid_: Tracking consent (it does not say which tracking), engagement consent, open tracking
opt-out, Do Not Track

**Consent observation**:
Something that says a person gave or withdrew consent for a Destination on a Channel: a STOP or START,
a blocked or unblocked bot, a button, a link, a member's action, a form, an import. Each is applied
once, in the order it occurred (the provider's time or sequence where there is one, else when the
Instance received it), never the order it arrived: one older than the state standing only joins the
history (the System event `contact.consent_superseded`, at its own time), and of two that cannot be
told apart the refusal wins. Provenance rules decide first which observation may replace which.
_Avoid_: Consent event (an Event is one record of it), opt-out message, consent update

**Engagement tracking default**:
The Workspace's choice for a Destination with no Engagement tracking consent: `track` (until the
Workspace changes it) or `dont_track`, for the Workspaces whose regulators require consent before
an open is measured. Turning it to `dont_track` withdraws the tracking of the messages already sent
to every Destination with no `granted`, and keeps what was recorded of them.
_Avoid_: Tracking mode, privacy mode

### Sending

**Broadcast**:
A send to an audience on one Channel, fixed when it is created, sent once (draft → scheduled →
sending → sent / failed / cancelled): authored and scheduled by hand, or made as an issue of a **Broadcast
series**, which it then cannot be edited apart from. Its content is one or more **Variants**, each a
Message content of that Channel's shape (several make a **Split test**), and exactly that Channel's
content is stored; its lifecycle, audience, Sender, Recipients and
figures are the same on every Channel, and its Sender is one of its Channel (or that Channel's
default). It is never converted to another Channel, nor copied into one. A new Broadcast asks for
its Channel first, among the Channels the Workspace has an enabled Sender for, and the
Broadcasts of every Channel share one list with a Channel column and filter. Its audience is a
Segment or all Contacts, always chosen as such, never the absence of a choice, reached at the Channel's Destination: a Contact without one is never a
Recipient. An SMS Broadcast needs an SMS Sender in the Workspace to be created at all. Scheduling pins the
**Segment version** that is latest then, so a later edit of the Segment does not change who the Broadcast reaches;
the pinned version is resolved and **frozen into Recipients at send time**, then filtered per-recipient by
Send-eligibility. Sends under the
shared "broadcasts" unsubscribe scope, or its **Topic**'s, which, like every Unsubscribe, is separate per Channel. There is no "active contacts" audience — eligibility is
derived, not a contact status. "Audience" is prose for whoever a Broadcast reaches; the thing
that picks them is always a Segment, and names say Segment.
_Avoid_: Campaign, newsletter blast, mailshot, email blast

**Cancel**:
Stopping a Broadcast while it is sending: no Recipient without a message is sent to after it, what
the provider already took still goes, and the Broadcast is `cancelled` for good; the Recipients it
did not reach count as cancelled. On `site` it also ends the messages already sent, and is offered after the
send as well (ADR 0361). It only narrows reach; reaching them later is a new Broadcast to a
Segment. From
`scheduled` the way back is Unschedule.
_Avoid_: Abort, stop, pause, Unschedule (that returns a scheduled Broadcast to draft)

**Variant**:
One version of a Broadcast's content: a Message content of its Channel and, on email, its own sender
name. A Broadcast has one Variant, or several in a Split test; its Channel, Sender, audience and
send time never vary between them.
_Avoid_: Version (that is an Automation's), A/B version, path (that is a Split's)

**Split test**:
A Broadcast with several Variants, tried on a test share of its Recipients (split evenly between
them, by Contact) for a fixed time, after which the **Winner** goes to the rest. Its winner metric,
chosen before it is armed, is the click rate or the **Revenue per recipient**, counted over tracked
messages only, never opens. At a test share of 100% there is no rest. On `site` it is always 100%, for 7 days or until
the Expiry (ADR 0364).
_Avoid_: A/B test (as a synonym), experiment, campaign test, Split (that is an Automation Step)

**Winner**:
The Variant of a Split test that goes to the rest of its Recipients: picked when the test ends by the
winner metric, or by hand before. The leader goes to the rest even below 95% confidence, but the
report then names no Winner. On `site` it is only named in the report and goes to nobody.
_Avoid_: Champion, best variant

**Broadcast recipient**:
The per-(Broadcast, Contact) record — the frozen audience snapshot taken at send
time. It holds no delivery or engagement state of its own: its send ends in exactly one Outbound message
(sent / skipped / failed / unconfirmed), and it is _pending_ until then. Its only stamp is the unsubscribe
(set once). The first human open and click are stamps of the Outbound message too (`opened_at`,
`clicked_at`, set once, a machine hit sets nothing), whatever surface sent it; they are also the
`email.opened` and `message.clicked` Events. Delivery figures (delivered, bounced, complained) are read from
the Outbound message's delivery result, never counted from Events. A Broadcast's figures (recipients, sent,
skipped, failed, pending, opened, clicked, unsubscribed) are derived from its recipients and
their messages and never stored, so they are live while it sends. Each Channel reports its own: a
Telegram Broadcast has no delivery or open figure. SMS reports delivery and non-delivery.
Neither has email bounce or complaint figures. A Contact with several Bindings on the Broadcast's
bot is one Recipient and one Outbound message, sent to each of its chats. Under a **Local-time
schedule** it also holds its due moment, the time in its zone when it was frozen, before which it is
not sent. Contrast Segment, which is a live query and never materialized.
_Avoid_: Send log, delivery row

**Outbound send**:
The one act of sending a single message on any surface (Broadcast, Automation step,
Transactional) and any Channel. It is asked with the Channel's Message content and runs one
pipeline: the Workspace freeze check, the Send route of that Channel, the targets and
Send-eligibility of each on the Channel (a send none of them passes is Skipped, recorded with no
claim), the claim of the Outbound message, rendering, the Provider limit and Send cap, the provider
call, and the **Outcome** recorded as `message.sent`, `message.skipped`, `message.failed` or
`message.unconfirmed` when final. Only a per-Channel
**renderer** and **provider adapter** differ: email's hold the Sending-domain gate, the unsubscribe
footer and List-Unsubscribe, the open pixel and DKIM signing, and the System sender is email's
alone. Adding a Channel adds its renderer and adapter to the Outbound send and its
providers to the catalogue, and touches no step of the pipeline. On a Channel of Bindings one Outbound send reaches every Binding the Contact has
on the Sender, each passing Send-eligibility on its own; a Contact with no Destination on the
Channel is Skipped. Every surface goes through it; none re-implements any part.
_Avoid_: Delivery pipeline, send path (unqualified), mailer

**Send route**:
The one answer to how a send on a Channel leaves through a Sender of that Channel: the one it
names, else that Channel's default, never another Channel's, with the provider adapter built for
it, whether that sender delivers outside, its Provider limit and why it cannot send, if it cannot.
A named Sender that is disabled, deleted or of another Channel holds the route
(`no_integration`), never the default in its place. Every send asks it (Outbound send, a Test send,
the Broadcast planner's pace), and so do the moments that arm a send: an Automation's Publish (with
an email step) and a Broadcast's Schedule are refused while the route cannot send. A draft may still
name such a Sender, and one disabled after Publish holds the sends.
_Avoid_: Provider resolution, sender lookup

**Test send**:
A Broadcast's author sending it to one address they name, to see the mail before it goes out. On
SMS and WhatsApp the address is a phone number they type with its country code, sent through the
Broadcast's Sender with sample merge data, no unsubscribe link and no delivery report asked
for. On email it is the mail as the marketing send makes it (the footer, List-Unsubscribe, wrapped links and pixel), with every token inert: a click redirects and records nothing, the unsubscribe link records nothing and its page says it was a test. The editor's Preview renders the same way with sample data, and a Test send's result names the sender that made it (the System sender or a Sender of the Workspace). Telegram and push have no Test send. On `site` it goes to one Contact the author picks, with that Contact's own data, and is stored as a Site message that ends after an hour and counts nowhere (ADR 0371). It skips Send-eligibility and, on every other Channel, leaves no Outbound message; on none does it leave a
`message.sent` Event, so it never shows in Activity or the rates. It goes through the Sender the Broadcast sends through (its own, else
the Workspace's default). While none of the Workspace's Sending domains is verified and that
Sender delivers outside (or there is none to send through), it goes from the System sender, and
only to the address of the User who asks. Through a Test inbox, which delivers nowhere outside, it
goes through that Sender and is captured, and the editor says it was not sent to that address.
_Avoid_: Preview (that is rendering without sending), dry run

**System sender**:
The Instance's own sending identity for the Notices (welcome, email verification, password reset,
invitations, the unverified-domain notice) and for a Test send from a Workspace with no verified
Sending domain. It belongs to no Workspace and is absent on an Instance with no outbound mail.
_Avoid_: No-reply sender, platform mailer

**Notice**:
A message sphericon sends through the System sender, on its own behalf (or, for a **Notify**, in a
fixed frame around its Workspace's short text), to a person who must know that something happened:
a User their account's links and notices (a verification link, a password reset, a removed Passkey),
a Member their Invitation or Second factor deadline, the Owners of a Workspace what happened to its
standing or its configuration (a suspension, a lost domain, a **Connection** that stopped sending, a
disabled Webhook endpoint), and Members what a Notify of their Workspace tells them. Every Notice is
a reaction to a domain event, never a step of the change itself. Not a Workspace's mail to its
Contacts, which goes through Outbound send.
_Avoid_: Notification, platform mail, system email

**Notice delivery**:
Sending the Notices a domain event calls for, and deciding which they are: who is told and what, read when the event is
handled, with a link minted then. A Notice of a change undone since (a suspension lifted, a
requirement switched off) is not sent. Each Notice is sent and retried on its own, and none about
an erased Contact is sent.

**Outbound message**:
The durable record of one Outbound send — which surface and which of its records it belongs to,
the Sending source (none for Transactional, a confirmation email or a Preference page fresh link), the Sending domain, the provider's message id, whether
it went out tracked and whether its tracking was withdrawn since (it then counts as untracked, for
good), the outcome, and the lasting delivery and human engagement figures. Human opens, clicks and email
delivery results keep the earliest time the Instance observed each kind, independently of the
order in which observations are handled; machine engagement contributes nothing. Those figures
may lag behind the recorded Events, but accepted observations survive the Contact's Erasure as
anonymous reporting data, and old figures do not shrink when Events expire. Other Channels record
delivered, read and undelivered where they report them.
Delivered and undelivered are final: the first of them stamps and the other never follows, so a
late report cannot move a message backwards, and a message with no final report has neither.
Claimed before the provider is called, under a per-logical-send idempotency key, so a
retry never sends twice: it goes out at most once, and a message the provider may have taken without
answering ends **Unconfirmed** rather than being sent again. Holds provenance and outcome, never rendered content. A Broadcast
recipient points at its Outbound message; it does not replace it.
_Avoid_: Send log, delivery row, email record

**Outcome** (of an Outbound send):
Either **per-recipient** and final for that destination — _Sent_, _Skipped_ (no Destination on the
Channel, Suppression, Unsubscribe, missing Confirmation, no local time in which a marketing SMS
may go, a Broadcast Recipient over the **Frequency cap**, a Site message whose **Expiry** has passed, or a
Contact in the **Control group**), or a
permanent failure of that one message
(on Telegram, a message the Bot API refuses for its content; on SMS, a number the provider refuses,
which fails that message alone and lets an Automation go on), or _Unconfirmed_ — or
**per-source** and reversible: a **Hold** (Workspace suspension, Staff hold, an unverified
Sending domain, no Sender, a provider that has stopped the customer's account, a provider that
refuses the Sender's credentials or account (`provider_refused`), or
a WhatsApp template Meta has paused or disabled) or a **Deferral** (the Sender's Provider
limit or the Workspace's Send cap is spent, or the provider asks to slow down or does not answer; per recipient, a
marketing SMS outside its Sending window or an Automation send over its Frequency cap), after which the
same messages may still be sent.
_Avoid_: Status, result (unqualified)

**Unconfirmed**:
The final Outcome of a message handed to its provider with no answer whether the provider took it (a
timeout, a broken connection, a worker lost mid-call). It is never sent again, counts against every
cap as a sent message does, and is never counted as accepted.
_Avoid_: Unknown, lost, pending (a pending message has not been handed over)

**Provider limit**:
How fast a Connection may send, mirroring what the customer's own provider account allows: a
maximum messages per second and a maximum messages per rolling 24 hours, shared by every
Sender through the Connection (ADR 0327). The provider reports its own where it can (SES,
WhatsApp), a known fixed limit is filled in when the Connection is authorized (30 a second for a
Telegram bot), and a user may set one on the Connection; the lower of the two applies (the user's
on a tie), and with neither the Connection is unlimited. A Sender whose provider limits the
route itself (the throughput of a WhatsApp number) has that per-second limit under its Connection's (ADR
0403). A Sender of a Built-in provider has none. It protects the customer's provider account, not the platform. Applies to Broadcast and Automation sends; Transactional sends are never
delayed or deferred by it but still count against the 24-hour total. That total counts calls to the
provider, one for each chat of a Telegram message and each address of an email; a call the provider
refused does not count, and an unanswered one does (ADR 0406). Broadcasts leave the **Daily
headroom** of the total free.
_Avoid_: Send rate limit, send limit, throttle (as a noun for the limit), quota

**SES-compatible service**:
An email provider other than Amazon SES that takes the SES API at an endpoint of its own. An
Sender connects to it or to Amazon SES, chosen when the Sender is created and never
changed. It reports no limit of its own, so the customer gives its Provider limit.
_Avoid_: Custom SES, SES endpoint (as the name of the service)

**Send cap**:
The most messages a Workspace may send per rolling 24 hours across all its Senders and
Channels. Each message counts once, whatever its Channel and however many attempts it took; one that did
not go out does not count, and an **Unconfirmed** one does (ADR 0406). It is set by
a Staff member as a platform reputation-protection measure and not editable by the Workspace.
Only a `saas` Instance has it: a self-hosted Instance does not limit what its Workspaces send. It
slows sending rather than stopping it: a spent Send cap is a Deferral, and the Workspace sees the
cap and that the platform set it. The Instance may give every new Workspace one by default; with
none set, a Workspace has no Send cap. Transactional sends count against it but are never delayed
by it, and Broadcasts leave its **Daily headroom** free. Distinct from the Provider limit, which the customer's provider imposes, and from Workspace
suspension, which stops sending outright.
_Avoid_: Quota, plan limit, allowance, throttle, ceiling (unqualified)

**Daily headroom**:
The last tenth of a maximum per 24 hours, a Provider limit's or a Send cap's, which Broadcasts leave
free so that Automation and Transactional sends have something to go out with. A Broadcast stops when the
messages counted, of every source, reach the rest of the maximum, and goes on when they come back; a
maximum under 10 has none (ADR 0406). The word is not used in the interface.
_Avoid_: Reserve, buffer, safety margin

**Frequency cap**:
The most marketing messages a Workspace lets one Destination receive on a Channel per rolling
period (three per 24 hours on SMS unless it changes it, none on email, Telegram and `site`; with caps of its
own for countries on a phone Channel). Every Broadcast, series issue and Automation send counts;
Transactional sends and messages the person asked for do not; a message to several Destinations
counts once for each. Over it a Broadcast Recipient is
Skipped and an Automation send is deferred, for one period at most, then Skipped. A **Personal
frequency cap** on the Destination holds beside it, the stricter of the two winning. Distinct from the Send cap (per Workspace) and the
Provider limit (per Connection).
_Avoid_: Fatigue limit, rate limit, throttle, quota

**Personal frequency cap**:
The cap a person sets on their own email or Telegram Destination from the **Preference page**: at most
one marketing message a week. It counts what the **Frequency cap** counts and holds beside it. Anyone
may set it; only the person clears it, on fresh proof of the address.
_Avoid_: Opt-down, snooze, frequency preference

**Deferral**:
The reversible, per-source Outcome of an Outbound send that found its Connection's Provider
limit or its Workspace's Send cap spent, or its provider asking to slow down or not answering: the
message is not consumed and is retried when capacity returns or the provider answers. Unlike a _Hold_,
nothing is wrong with the source, so it carries no hold reason and a
Broadcast stays _sending_ with a progress estimate instead of a blocked state. One kind is per
recipient: a marketing SMS outside the recipient's **Sending window** is deferred until the window
opens, and an Automation's send over its Destination's **Frequency cap** is deferred for at most one
period; an Automation's send step waits with either. A deferred message goes through every check
again when it is retried. A send short of a token under a maximum per second by a moment is not
deferred: it waits for its turn and then goes.
_Avoid_: Throttled, rate-limited (as an outcome), delay

**Hold**:
The reversible, per-source Outcome that stops sending without consuming recipients: a Broadcast
pauses with its remaining recipients pending, Automation Enrollments wait, a Transactional request
is refused. Distinct from _Skipped_, which is final for one destination. The reasons are
`workspace_suspended`, `workspace_pending_deletion`, `staff_hold`, `no_integration`,
`unverified_domain`, `settings_unusable`, `provider_stopped`, `provider_refused`, `template_unavailable`,
`high_bounces` and `content_refused`. `settings_unusable` holds every Sender of a Connection whose
stored settings the app cannot use (they do not open, the adapter does not read their version or refuses
them); a new authorization lifts it (ADR 0349). A topic or an Import stream the adapter no longer offers
holds nothing: only that subscription or stream stops. `template_unavailable` holds a WhatsApp Broadcast or one send step whose Meta template is
paused, disabled, rejected, deleted or no longer marketing (ADR 0079). While Meta may let it be sent
again, one message is retried about hourly after the template is read from Meta; once withdrawn,
nothing is retried until another template is picked. A Hold of the Workspace or of the Send route
ranks above it. `high_bounces` holds one
email Broadcast whose hard bounces passed the core's limit, and `content_refused` one SMS Broadcast whose
text was refused too often; these two alone are lifted by a person: a Member continues or cancels the
Broadcast in the frontend. `unverified_domain` holds a send that
had started from a verified Sending domain and no longer sends from one, since a send does not
start without one.
`provider_refused` is found at send time: the
provider refused the Sender's credentials or account (Telegram's 401, a revoked bot token, a
suspended Twilio account or a number it cannot send from), the Sender
keeps that standing until it is saved again or its Connection gets credentials the provider accepts,
and only the work that sends through it waits.
_Avoid_: Block, failure, ban

**Sent** (vs delivered):
The provider's acceptance of a message is recorded as `message.sent`. **Delivered** means
the receiving side accepted it, as reported by a Delivery notice (`message.delivered`). Neither establishes that
the recipient saw it. Telegram and web push report nothing after Sent. A Broadcast's send rate
is the share of targeted recipients whose message the provider accepted.
_Avoid_: Delivered (for the accepted-by-provider sense), Sent (for the receiving-server sense)

**Transactional send**:
An email to one Destination triggered by the customer's own application through the `/api`
surface (e.g. password reset, receipt, OTP), which may carry copies, a reply address and files that
the Message does not keep (ADR 0397) — the third send surface alongside Broadcast and
Automation, and what makes sphericon one service for marketing _and_ transactional. It carries no
Sending source and is **never** authored as a campaign: the app supplies a Destination, a
referenced Template id, and per-call variables, and the content is rendered at send time. It
skips Unsubscribe (Send-eligibility layers 2–3 — you cannot opt out of your own password
reset) but **still respects Suppression** (a hard-bounced or complained address is never
sent to, transactional or not). Unlike marketing, it binds its Template by _reference_, not
by copy (see Template).
_Avoid_: Notification, system email, trigger (that is the Automation term), API send

**Automation**:
A Workspace's sequence started by an Event or a date. When its Trigger fires for
a Contact, the Contact is enrolled and walks the Automation's ordered steps (send on a Channel, wait, …), the one
surface where every Channel meets. Each
Automation is its own unsubscribe Sending source. What it does is its **live version**: an edit
writes a draft, and only **Publish** makes it live. Publishing starts enrolling; deactivating
stops _new_ enrollments and ends the in-flight ones (`exited`), so their waiting steps send
nothing, and ends the live Site messages it sent (ADR 0361).
An Automation is never deleted: it is **Archived** once no Enrollment is active, which hides it
and enrolls nobody while its Enrollments stay.
_Avoid_: Workflow, flow, journey, drip, campaign

**Automation version**:
One copy of an Automation's definition: its Trigger, its exit and goal events, and its Steps (each send step names its own Sender). The **live
version** is the one new Enrollments begin on; the **draft** is a newer version that edits are
written into, rewritten in place until it is published. A live version is never rewritten, and an
Enrollment stays on the version it began on. The name belongs to the Automation, not to a version.
_Avoid_: Revision, snapshot

**Rule version**:
One copy of a Rule's definition: its Trigger events, its Condition and its Actions. Live and draft
as for an Automation version; a Firing runs the version that fired.
_Avoid_: Revision, snapshot

**Superseded version**:
A version of a Versioned definition that was live until a Publish made a newer one live. It is never
rewritten and never live again; the Enrollments and Firings that began on it finish there.
_Avoid_: Archived version (archiving is the object's), old version, previous version

**Versioned definition**:
An object whose definition is kept in versions, a **live version**, a **draft** and the **Superseded
versions** before them, and changes only by **Publish**; its name, whether it is active and its
archiving (a Rule is deleted instead) stay on the object. Today the Automation, the Rule,
the On-site form and the **Broadcast series**. They share one lifecycle: an edit writes the draft, Publish makes it live,
**Revert** drops it, Deactivate stops the object, and Archive makes it inactive too, so restoring it
never re-arms a send or brings a form back onto a site.
A Broadcast is not one: past draft it holds a pinned **Segment version** of its audience instead.
_Avoid_: Versioned entity, revisioned object, publishable

**Operation effect**:
What an operation of the app's API does, one of five: it reads, creates (only adds), changes (alters,
replaces or moves what exists to another state), removes, or sends (arms, starts or withdraws mail to
people outside the app: Schedule, Unschedule, Publish, an Email send). A send-class operation
is one whose effect is to send; an agent needs the send lock for it, and its host is told to confirm it.
_Avoid_: Side effect, operation type, verb

**Publish**:
The send-class act that makes the draft of a Versioned definition (an Automation, a Rule, an
On-site form, a Broadcast series) its live version and makes it active; with no draft, it makes the
live version active again. The only way the definition of a live one changes.
_Avoid_: Activate, launch, go live, deploy

**Approval**:
A person's yes to one act that sends or changes what is sent, or that changes an **Organization**: a
Schedule, a Publish, a message to one address, an edit of a Template that a Transactional send uses,
or an agent's change of an Organization's Workspaces or people. A Member gives it by doing the act in
the frontend, or by answering the question an agent's client shows them when the agent asks to do it. It
holds for that act as it was shown, and for no later one.
_Avoid_: Confirmation (a Contact's consent), consent (what a User gives an **Agent connection**), authorization

**Persistent approval**:
An Approval given in advance to an **Agent connection** or an API token, for messages to one address
only. It never covers an email with copies, a Schedule or a Publish, and ends with what it was given to.
_Avoid_: Always allow, pre-approval, auto-approval

**Revert**:
Dropping the draft of a Versioned definition, so that its live version is again the latest. It changes nothing that sends or shows.
_Avoid_: Discard (that is a delete that keeps the row), reset, undo

**Trigger**:
What enrolls a Contact into an Automation: an **Event matcher** (e.g. "contact.created", a custom
event, `contact.tagged` where `tag` is `vip`) matched by the Event's resolved identity,
or a **date** from a field of the Contact
(`birthday` or a datetime Custom field) with a recurrence (every year, or once), an offset in days
and a local time, reached in the Contact's time zone or else the Workspace's. Not a separate
entity — one Trigger per Automation version. A Segment starts no Automation (ADR 0346).
_Avoid_: Hook, entry condition, Segment entry

**Exit event** / **Goal event**:
**Event matchers** an **Automation version** names beside its Trigger: an Event matching one of its
exit events ends the Contact's active Enrollment on that version as `exited`, its one goal event as
`goal_reached`. Matched by Contact alone, and only an Event that occurred once the Enrollment began
(when its triggering Event occurred, not when the Enrollment was written); a machine open or click
and loaded history never count. One handled before the Enrollment was made ends it as it is made,
by the first such Event since the trigger; one handled while it is being made waits for it.
The Enrollment's own triggering Event never ends it, so they may share the Trigger's action; the
goal and an exit event may share one too, and an Event matching both reaches the goal.
An `email.unsubscribed` exit can require that the Contact left this Automation, its Topic or all
marketing email. It matches the **Sending source** the Contact left.
_Avoid_: Stop condition, exit criteria, conversion

**Event matcher**:
An Event action with a Channel selection where applicable and an optional filter on its properties (`contact.tagged` where `tag`
is `qualified`). Triggers, exit events, goal events and **Wait for event** use it to select Events. The filter says which Event, never which Contact; a test of the Contact is a Rule's
or a Wait for event's Condition's. A message's Events may be filtered by the Broadcast or Automation
that sent them.
_Avoid_: Entry condition, event filter (unqualified), trigger condition

**Enrollment**:
One Contact's passage through an Automation, identified from entry to outcome by its Enrollment id.
A Contact can have one active Enrollment per Automation or one per **Enrollment key** value.
The **Entry policy** governs re-entry for Event Triggers. A date Trigger
enrolls once per occurrence (once a year for a yearly date). One Event enrolls a Contact
in an Automation at most once. One a date Trigger starts begins at the date occurrence, with an
empty `event`. Any other begins when its triggering Event occurred (when a Rule enrolls, the Event the
Rule fired on; when an **Enroll** step does, the moment it runs, with a copy of its own Enrollment's
`event`). It keeps a copy of that Event's action and properties, taken
when it begins and never changed, which every email and HTTP step renders as `event` (the
shape a Rule's HTTP action binds); an Enrollment no Event began has an empty `event`. It also keeps
the Event each **Wait for event** it passed arrived on, as `awaited.<name>`. Stands on one
**Automation version** (the one live when it was made) and holds the current step in it, and a
terminal state:
`completed`, `failed`, **`exited`** (left early) or **`goal_reached`** (its goal event was recorded).
It ends at the moment it reaches that state, and the Automation report counts its outcome on that
moment's Report day and its duration from when it began.
An email Unsubscribe from this Automation, its Topic or all marketing email skips covered send
Steps in active and later Enrollments. An Enrollment advances after a skipped Step, and the skip
is recorded and reported. A matching exit Event ends the Enrollment, and deactivating the
Automation exits every active one (ADR 0212). Following an Automation-scoped Telegram link still
exits active Enrollments in that Automation. Lifting an email Unsubscribe restores future send
eligibility subject to the other send checks. Earlier skipped Steps and terminal Enrollments keep
their outcomes, and a later Trigger follows the **Entry policy**.
_Avoid_: Run, automation run, journey instance, subscription

**Entry policy**:
Whether an Automation version with an Event Trigger enrolls a Contact again: `once`, the default (a
Contact with any Enrollment in the Automation is not enrolled again), or `again` (once the previous
Enrollment has ended, after a cooldown counted from its beginning, one hour at least). Whatever the policy, a
Contact has one active Enrollment at a time, or one per value of the version's **Enrollment key**, and
an entry caused by a chain that passed through the same Automation is skipped.
_Avoid_: Re-entry setting, frequency, recurrence (that is a date Trigger's)

**Skipped entry**:
An entry into an Automation that its entry checks refused, recorded with the Contact, the triggering
Event, date occurrence or Rule Firing that tried, the reason (an active Enrollment at the Event's moment, `once`,
and the reasons of the Entry policy) and the moment it would have begun. One per Automation and
Event, date occurrence or Firing; never deleted by age and erased with its Contact. The
Automation report counts them by reason. An Event its Trigger's filter misses is no entry and is not
recorded.
_Avoid_: Rejected enrollment, failed entry, skipped send (that is a send step's)

**Enrollment key**:
A property of an Automation version's Trigger Event (`order_id`) by whose value a Contact may have
several active Enrollments at once, one per value: a series per order. An exit, goal or awaited Event
carrying the property acts on the Enrollment of its value, one without it on all of them. At most 10 active and 10 begun in a day per Contact.
_Avoid_: Dedup key, idempotency key, flow per order

**Step**:
One node in an Automation's sequence, with an id it keeps in every version; an Enrollment points at
exactly one current Step, whose **execution** does what the Step says for the enrolled Contact and moves the
Enrollment on. Its kinds: **send** (a message on one Channel, the Channel fixed by the step,
through the Sender the step names or that Channel's default; it holds its _own copy_ of
Message content, per the marketing copy-at-author-time rule, except on WhatsApp, where it references
a WhatsApp template), **wait** (a delay before the next
Step), **apply tag** / **remove tag** (change the enrolled Contact's Tags; they send
nothing and move straight on), **Set field**, **Enroll**, **Notify**, **HTTP step**, **Branch**,
**Split**, **Wait for event** and **Wait until** (below) and **end** (it finishes the path and ends the Enrollment
as `completed`). There are no parallel paths: an Enrollment is at one
Step at a time.
_Avoid_: Action, node, block, stage

**Step record**:
What an Enrollment keeps of one Step it reached: when it reached and left it, the path taken at a
Branch, a Split or a Wait for event (at a Branch, whether each path's Condition was true, false or
unknown), a wait's due moment, why the Step was skipped, and, while the Enrollment runs, the Event a
Wait for event arrived on and an HTTP step's response. One per Enrollment and Step; the Enrollment
timeline and the reports per path read them.
_Avoid_: Step run, step log, node execution

**Enrollment timeline**:
What one Enrollment went through, read from its Step records and what its sends recorded: each Step
and when, the path taken and, at a Branch, whether each path's Condition was true, false or unknown
(never the values tested), each wait's due moment, each send's outcome and an exit or goal.
_Avoid_: Log, trace, debug view

**Path preview**:
The path one Contact would take through an Automation version now, computed without writing or sending
anything: Branches on the Contact's data, a Split by its hash, waits counted from now, a Wait for event
as the author assumes it ends, each send's rendered message and whether it would be sent, deferred
(with the cause and until when) or Skipped.
_Avoid_: Simulation, dry run, test mode

**Branch**:
A Step with an ordered list of **paths**, each a **Condition** and a nested sequence of Steps, and a
last path, `otherwise`, with none; the paths rejoin right after it. The Enrollment takes the first
path whose Condition holds. A path may be empty ("go on") and may hold another Branch. It is
evaluated once, when the Enrollment reaches it, and the path taken is kept on the Enrollment. Beside
the Condition's usual tests it can ask whether the message a given send Step sent to this Enrollment
was opened (a Site message: viewed) or clicked: _unknown_ when the message went out untracked, the Step was skipped or the
Enrollment never passed it. When the first path whose Condition is not false is unknown, the
Enrollment takes the unknown path, a path of its own (empty means go on), which a Branch that asks
must have.
_Avoid_: Split (that one chooses by weight), decision node, if/else node, filter

**Conversion window**:
How long after an Enrollment passes a **Split** its goal or a **Result** still counts for the Split's path, set on
the Split (7 days until set); an Enrollment is counted in a path's rates of them only once that long has
passed. Not the **Attribution window**, which credits an Order to a click.
_Avoid_: Experiment window, test window

**Split**:
A Step with two or more weighted paths, its weights summing to 100, which rejoin right after it; the
Contact's path is fixed by the Contact and the Step (and, in a date-triggered Automation, the
year, and when Contacts are enrolled again, the Enrollment's ordinal), so the same Enrollment lands
on the same one, and it is kept on the Enrollment. An empty path is a holdout group. Used to test one path
against another: the report compares each path with the first, the control, on its goal rate within
the **Conversion window** (and a content variant on its click rate and **Revenue per recipient**) and
says whether a difference is significant. It compares them on each **Result** within the same window too, with no such
verdict. No winner is picked for the author.
_Avoid_: A/B test step, experiment, variant (that is a Broadcast's), random branch

**Wait for event**:
A Step that holds the Enrollment until an Event arrives or a timeout passes, then takes `arrived` or
`timed_out`, two paths that rejoin after it. It waits for an Event one of its **Event matchers**
names (with an optional Condition on the Contact), counted from when the Enrollment reached it, or for an open
(of a Site message, a **View**) or click of the message an earlier send Step sent to this Enrollment, counted whenever it happened.
Waiting for an open or click has an _unknown_ path of its own, taken when that message went out
untracked or was never sent to this Enrollment. It has a name, and an Event that arrived is kept on the
Enrollment for later Steps and Branches to read as `awaited.<name>`.
_Avoid_: Wait until (a calendar wait), wait with condition, delay

**Wait until**:
A Step that holds the Enrollment until a calendar moment: the next local time of day, optionally on
chosen weekdays; a date the Contact holds with an offset and a local time; or a window of weekdays
and hours, which an Enrollment arriving inside it passes at once. The moment is fixed
when the Enrollment reaches it, in the Contact's time zone or else the Workspace's; one already past,
or a date the Contact lacks, moves the Enrollment on at once.
_Avoid_: Wait for event (that one waits for an Event), schedule, delay, send window

**Set field**:
A Step kind, and a Rule Action, that gives one **Custom field** of the Contact a value, a literal or
a property of the Event the Enrollment began with, of one a Wait for event arrived on or of the body
an earlier HTTP step's response kept (for a Rule, the Event it fired on), or clears it. When that
source lacks the property or holds a value the field's type does not read, it is
skipped and the Enrollment moves on. It never creates a field and never writes a core field.
_Avoid_: Update contact, set attribute, set property

**Enroll**:
A Step kind, and a Rule Action, that enrolls the Contact in another Automation's live version. As a
Step, the Enrollment that ran it goes on, and the new one begins when it runs, carrying the same
`event`; as a Rule Action, the new one begins when the Event the Rule fired on occurred. An inactive
Automation, or an entry its **Entry policy** refuses, is a skip.
_Avoid_: Start automation, go to automation, jump

**Notify**:
A Step kind, and a Rule Action, that sends chosen Members of the Workspace a **Notice** about the
Contact: a fixed frame (what sent it, which Contact, a link to it) and a short plain text from its
author, in which what the Contact supplied is inert text. Its recipients are Memberships, never
addresses, and a Workspace's Notify Notices are capped per hour.
_Avoid_: Alert, team email, internal email, notification

**HTTP step**:
A Step kind that **sphericon calls** a third party's URL (a Slack, Zapier or CRM hook) for the
enrolled Contact. It holds its _own_ URL, headers and a templated JSON body (the author-time copy
rule again), and signs the request only when its author sets a secret. The Enrollment moves on
after a 2xx; when the retries are spent it becomes `failed`, recording the status or the kind of
error and the first 1 KiB of the response, never skipping the step. It has a name, and a 2xx response
that is a JSON object is kept on the Enrollment, with its status, for later Steps and Branches to read
as `http.<name>`, untrusted. Distinct from a Webhook endpoint: that one is subscribed to events, this
one runs when an Enrollment reaches it.
_Avoid_: Webhook step, action

**HTTP step preview**:
Calling an HTTP step's URL once with its headers and body rendered against sample or chosen data, to
see the response before the Automation is published. It calls the third party for real, stores no
Enrollment and records no step result.
_Avoid_: Dry run (an HTTP step preview does send the call)

**Firing preview**:
Showing what a Rule would do for one chosen Event and Contact: whether its Condition holds and which
Actions would run. It runs none of them and records no **Firing**.
_Avoid_: Dry run, simulation

**Broadcast series**:
A Versioned definition that makes an ordinary Broadcast, an **issue**, at each occurrence of its
weekly or monthly schedule in the Workspace time zone, from the content and the **Segment version**
its live version pinned at Publish. An issue carries the items of the series' feed that are new since the last one, and
an occurrence with none, or with an unreadable feed, is skipped; so is one while the previous issue is still
sending. It sends as any Broadcast does, under "broadcasts" or its **Topic**.
_Avoid_: Recurring campaign, newsletter, RSS campaign, drip (that is an Automation)

**Template** (email template):
A workspace-scoped, named, reusable piece of email content — a **starting point copied at
author time**. Email only: on the other Channels a message is written where it is sent, and
WhatsApp's library is its WhatsApp templates. A Broadcast or Automation step takes a _copy_ of the template's content with no
reference back, so editing or deleting a Template never changes any already-authored or sent
message. A content library, not a live layout that propagates.

This copy-at-author-time rule is for **marketing** sends (Broadcast, Automation send step). A
**Transactional send** binds the _opposite_ way: it references a Template by id and renders
its current content with per-call variables at send time, so fixing a typo in a receipt
template instantly corrects every future receipt — without the customer redeploying their
app. Two deliberately different binding models, one per surface: marketing copies (sent
content is immutable history), transactional references (the template is live).

A Template's **purpose**, chosen when it is created, is marketing or transactional: a marketing
Template is copied into Broadcasts and Automation steps and carries the Brand kit's footer; a
transactional one is referenced by a Transactional send and holds no unsubscribe link or Postal
address (ADR 0255).
_Avoid_: Layout, theme, master, partial

**Message content** (a value, not an entity):
What one message on one Channel says, its shape fixed by the Channel and never shared between
Channels: on email a subject, a preview text (shown beside the subject in the inbox), a style (its
background, fonts, colors and button style) and a body of email-ready HTML; on SMS a text; on Telegram a
formatted text with an optional image and link buttons; on web and mobile push a title, a text, a
link and an optional image; on WhatsApp a WhatsApp template reference; on site the Presentations it is shown as, and what they share: a
title, a plain text, an image and one link, which a label makes a button (ADR 0371). Every Channel uses the same
Liquid merge tags. An email's image is referenced by its address, never carried inside the email, and may be an **Image** of the Workspace's image library, as a Site message's may; the other Channels' images are https URLs. A Telegram text is Telegram's HTML subset (`b strong i em u ins s strike del a code pre tg-spoiler blockquote`, `a` with an http(s) `href` only): merge-tag values are HTML-escaped, then the whole text is sanitized to the subset and balanced, and its length is checked as written (Publish of an Automation and Schedule of a Broadcast refuse it, by the same rule) and as rendered (`content_too_long` fails that one message): 4096 characters, or 1024 when the message has an image, where the text is the image's caption. A Telegram message may also carry an `https` image (sent by `sendPhoto`), up to 8 link buttons (one per row, an inline keyboard) and a link-preview switch (on by default). `{{ unsubscribe_url }}` is a merge tag on Telegram: it renders a source-scoped unsubscribe link whose token names the Channel, so it opts the chat's Telegram user id out of that source on Telegram only and leaves email untouched. An SMS text is plain: merge-tag values are written as they are, nothing is appended to it, and `{{ unsubscribe_url }}` renders the same source-scoped link for the phone number on SMS only. An SMS text is counted as written in characters and segments (the parts it is sent in): GSM-7 is 160 characters in one segment or 153 per segment, with an extension character (`€ { } [ ] ~ | \ ^`) counting two; one character outside GSM-7 (any Cyrillic, any emoji) makes the whole text UCS-2, 70 or 67 per segment. The editor shows the count as the text is typed and flags a text longer than the provider sends, and a save refuses it: the provider's length limit is in characters of the text's encoding, counted the same way (Twilio's: 1,600 in GSM-7, 700 in UCS-2; it caps no number of segments). A Telegram Broadcast holds the same Message content as a Telegram step (text, image, link buttons, link preview, unsubscribe button): its columns are the step's fields. One shared editor edits it, in the Automation step and the Broadcast. On email the message is the editor's document, written on every surface (ADR 0040), and its body
is the HTML the server renders from it and keeps with it. On email a Template is the saved,
named instance of it; a Broadcast and each email Automation send step each hold their own
copy; a Transactional send renders a _referenced_ Template's content with per-call variables.
The same value across surfaces — copied for marketing, referenced for transactional.
_Avoid_: Email body, content block

**Email block**:
One piece of an email's document, the unit an author inserts, moves and deletes: a text, a
heading, a list item, a quote, an image, a button or a divider. The pair of a **Form
block** on the email Channel.
_Avoid_: Element, component, node, section

**Variable**:
A value of the recipient inside an email's text, inserted as an element of its document and never
typed as Liquid: its name (`first_name`, `event.properties.amount`) and an optional **fallback**, the
text a Contact who has no value reads (ADR 0391).
_Avoid_: Placeholder, mention

**WhatsApp template**:
A message approved by Meta for the customer's WhatsApp account, created and reviewed there, not in
sphericon, and the only thing a business may send first on WhatsApp. A WhatsApp message in
sphericon references one by name and language and fills its numbered variables with merge tags;
its text stays Meta's, so the copy-at-author-time rule does not apply, and Meta may pause or
disable it after it is referenced.
_Avoid_: Template (unqualified, that is email's), HSM, message template

**Text part** (derived, never authored):
The `text/plain` alternative a sent email carries beside its HTML, derived from the _final_
HTML of that recipient (merge tags resolved, links already tracked, unsubscribe footer included)
and never edited on its own. A message is always HTML: a "plain" letter is an ordinary message
written without design, not a separate format or entity.
_Avoid_: Plain-text email, text template, text version

**Brand kit**:
A Workspace's visual identity as data — colors, fonts, logo, website, button style and footer. It
sets the style a message starts with (its fonts, colors and button style), where the starter Templates link, and what an agent is told to
use. Its footer is formatted content carrying `{{ unsubscribe_url }}` and `{{ postal_address }}` (or `{{ postal_address_line }}`), with a default when the Workspace sets none. Its values are written into a message when the message is authored, so changing the Brand kit
never changes a message that is already written. The **Preference page** reads it live, as the sender's page.
_Avoid_: Theme, style guide

**Image**:
A picture in a Workspace's image library: a file a Member or an API token uploaded and the permanent
public address it is served at. A message, a Template or the Brand kit's logo shows it by that address, and it is
delivered as a link, never inside the email.
_Avoid_: Attachment, asset, media, embedded image

### Operational

**Archive**:
Putting aside a Broadcast, Automation, Segment or **Event source input** removes it from active
use until **Unarchive** and preserves its history for reports. A row in **Live use** cannot
be archived.
_Avoid_: Delete, Discard, soft delete, hide

**Discard**:
What Delete does to a row of a kind other rows may refer to (a Sender, a Sending domain, a
Rule, a Sign-up item, a Workspace): the row leaves every list and every new work for good, yet is
kept, so what refers to it still shows its name and reports still count it. It is never restored,
except a Workspace within its window. A row in **Live use** cannot be discarded. A kind nothing can
refer to (a Brand kit, a Webhook endpoint, a Membership, an Invitation) is deleted
outright, and so is a Tag unless it is in **Definition use**. Fact rows (Events, Outbound
messages, Audit entries, Suppressions) are neither discarded nor deleted by age: only an erasure (of a
Contact or a Workspace), a refusal of engagement tracking and the Audit log's **Retention** act on
them.
_Avoid_: Archive, soft delete, trash, tombstone (a tombstone is what a removed row leaves: the row an
erased Workspace leaves, a **User tombstone**)

**Unchecked operation**:
A write of a domain module whose check needs what the module may not call (a module of a higher
context, or several modules), so a use case runs the check first and then calls the write. It keeps
every rule of its owner's rows (its input, the revision, the no-op of a repeated removal, the work
after the commit) and leaves the use case only the rule across modules; where that rule reads the
row, the operation is opened on the row, the use case runs the rule, and the operation is applied
(ADR 0145). It lives in a subpackage of its owner that only use cases may import (ADR 0110); called
alone it would break a rule the use case keeps, such as a Tag deleted while an active Rule tests it.
_Avoid_: Raw write, internal write, unsafe

**Live use**:
Work that will still send or act through a row: a scheduled or sending Broadcast, the live
version of an active Automation, any version an unfinished Enrollment stands on, an active Rule, and
an active Broadcast series. A Broadcast or step uses the Sender it sends through (its own, or its Channel's
default) and the Sending domain of the From address it actually sends from. A live On-site form that
asks for an email uses the Sending domain of the confirmation email while marketing email goes only to a
**Verified address**. A row in Live use
cannot be archived or discarded, and, the other way round, a write that arms such work refuses when
the Sender or the Sending domain it would use is already gone.
_Avoid_: Dependency, reference, in use

**Definition use**:
A definition that names a row: a Segment's Condition, the live version or the draft of a kept
Automation, Rule or Broadcast series, a **Segment version** an armed use pinned, or a **Result** of the **Results list**. A row in Definition
use is not deleted, nor changed in a way the definition would stop reading (a Custom field's type).
_Avoid_: Dependency, reference, in use

**Removal check**:
The check, under the Workspace's lock, that a row is in neither **Live use** nor **Definition use**
before it is removed, or changed in a way that would break what uses it (a Custom field's type); it
refuses naming them.
_Avoid_: Dependency check, in-use check

**Provider**:
A service or protocol available in the catalog, supplied externally or by the app itself.
A Provider can offer several Capabilities and appear in several Categories.

**Built-in provider**:
A Provider the app supplies itself, used with no Connection: nothing to authorize, no account to add.
A Workspace sets up its Senders directly. The Test inbox is one.
_Avoid_: Accountless provider, system provider

**Category**:
A catalog grouping that helps a Member find a Provider. Membership alone grants no Capability.

**Connection**:
One Workspace's named authorization to use a Provider account. A Workspace may have several
Connections to a Provider. A Connection may have no active Capabilities. What the provider says
about the account (that it stopped it, or refuses its credentials) is the Connection's, and holds
every Sender through it (ADR 0327).
_Avoid_: Integration (that is the service, which may have several Connections), account (alone)

**Integration**:
An outside service a Workspace uses for anything but sending: a store, a CRM, an **Ad platform**, a
customer data platform, a database. It supplies data, takes data, or both, as its **Capabilities** say,
and is one Integration whichever it does. Most are used through a **Connection**, and one may have several.
What sends messages is a **Sender** (ADR 0422).
_Avoid_: Sender, Connection (that is the authorization), Data source (that is the customer's own), app, connector

**Managed Connection**:
A Connection provisioned by the operator. The operator controls which changes a Workspace can make.

**Capability**:
A function a Provider offers, such as SMS sending or managing event subscriptions. For a
Connection, the Workspace chooses which of the Capabilities available to the authorized account
to activate.

**Import stream**:
A set of records an **Integration** offers for **Data sync**. A store can offer customers and
orders as separate streams.

**Data sync**:
An import of external records into a Workspace that can continue from saved progress and reconcile
later changes. A historical import is a Backfill by default; an Event that happened after the first
import of a reconciled stream began is live, as a **Business event** is. What a store records of a customer's email
marketing comes with the customer: a subscription is a **Confirmation**, and an unsubscribe is an
**Unsubscribe** from everything, which the store never lifts.

**Sync run**:
One execution of an **Import stream**, a historical import or a reconciliation of later changes, or one load
of a table of a **Warehouse feed**, or one read of a period of **Ad spend**, with its result and counts. A record the app refuses, or the adapter cannot return, is skipped, and the run names the last one. A resumed import goes
on in the same run, and the retries of a failing reconciliation or of a failing load are one run.
_Avoid_: Sync job, import (for one execution)

**Ad platform**:
A **Provider** where a Workspace runs ads and that takes lists of people to show them to, or to keep them from.
_Avoid_: Ad network, destination (that is an address)

**Ad audience**:
A use of a **Segment** that keeps a list at an **Ad platform** in step with the people of one **Segment version**,
through a **Connection**. The whole list is replaced once a day. It holds hashes of email addresses and phone
numbers and nobody the Workspace may not market to: a person with a Suppression, an Unsubscribe from everything or
a place in the Control group is not in it. A Member turns it on by stating that these people may be passed on for
advertising (ADR 0402).
_Avoid_: Audience (alone), custom audience, retargeting list, ad segment

**Ad spend**:
What an advertising campaign cost on one day, with its impressions and clicks where they are known. A row is
named by its **origin** (a file, the external API, an entry by hand or a **Connection**), its ad account, its campaign and its day, which is
the ad account's own; sent again, it replaces the one before. The campaign is named by its ID at its **Ad platform**, or by
its exact name where the origin knows no ID; within one origin, a row with only the name and one with an ID and the same
name are the same campaign. The same spend given through two origins counts twice: only a
**Connection** replaces the rows of another origin, where a Member chose so. A Member with the Permission `ad_spend:manage` enters by hand what a campaign spent over a period, an **entry**, and its
amount is spread evenly over the days (ADR 0427).
Each file that a Member imports is a **load**. A row of a file is of the load that gave it last. To undo a load deletes the
rows that are still its own, and what those had replaced does not come back.
A Member may turn on the **reading of ad spend** of a Connection whose Provider tells it. The history the platform keeps is
read first, then the last 30 days anew each day, since a platform corrects its figures; a campaign and day that it no longer
reports goes to zero once the whole period was read. A read that meets spend given by hand, by file or through the API
for the same campaigns and days waits until a Member chooses to replace that spend or to add the two up. The choice holds
from then on for the origin and ad account it was made for, and any other is asked about. Turned off, or
with its Connection deleted, the reading ends and what it brought stays.
_Avoid_: Ad cost, budget (that is what a campaign may spend), marketing expense

**Ad window**:
How long before an Order the **Source** it belongs to may be, in the **Report of campaigns**: 30 days until the Workspace
sets another. The report is read by it, so a change changes the whole past alike, where a change of the **Attribution
window** is for the Orders after it (ADR 0427).
_Avoid_: Attribution window (that of messages), lookback

**Report of campaigns**:
What each advertising campaign cost and brought over a period: its **Ad spend**, the Contacts whose first **Source** it is,
the new buyers (the people whose first Order is in the period), the Orders and their revenue. An Order belongs to the last
Source before it that is not `direct`, within the **Ad window**. It is found when the report is read and kept nowhere.
Visits without a campaign, Orders without a Source and a campaign whose spend no visit names have rows of their own, and
spend that is not known is unknown, not zero. An Order may also be credited to a message, by another rule, so the two are
not added up (ADR 0427).
_Avoid_: ROI report, ad attribution, campaign analytics

**Warehouse feed**:
A continuous copy of a Workspace's data in a database of the customer's own, such as ClickHouse or BigQuery,
written by the app through a **Connection** for the customer's reports. It carries Events, Contacts, Orders, **Ad spend**
and the names of what they refer to, and not the content of the messages sent. An **Erasure** reaches it. Each
table is loaded on its own: a failed load is tried again after a pause that grows, and one that only a person can
mend, such as a refused password, stops the table until the **Connection** is authorized again. A feed that stood
still for longer than deletions are remembered (30 days), or whose Instance had its database restored in another
PostgreSQL cluster or from a backup, **starts over**: the whole history goes into new tables beside the present
ones, which are read until each new one is full and takes its place. So does a table that the customer dropped, and
a Member may start the feed over by hand. Not a **Data sync**, which brings records in (ADR 0417).
_Avoid_: Destination (that is an address), export, Export stream, sync, warehouse (alone)

**Business event**:
An occurrence reported directly by a service, such as a store receiving an order or a support
desk closing a ticket. It can identify a Contact and record an Event independently of a **Data sync**.
It is always about one person: one it names by email, subject_id or international phone that the
Workspace does not know yet becomes a new Contact, with no consent. Its Identify is a **claim**, never proven, since
the service vouches for the delivery and not for the address a customer typed into it. An
occurrence of an account, a company or a deal with no one person is ignored. A **Backfill** creates
no Contact: a past occurrence of someone the Workspace does not know is ignored, and people arrive
through a customers **Import stream**.

**Notification reference**:
A service's verified pointer to an occurrence or an object it changed, which carries no usable
facts itself. The app keeps it before acknowledging the service and later resolves it into
Business events through the service, preferring the occurrence as the service stored it and
otherwise the object as it stands at the read. The Event takes the service's time; whether it is
live is judged by when the reference arrived. A reference to an object that no longer exists
ends ignored. What the callback alone said of the occurrence is kept sealed until the reference is
resolved, and an Erasure of the person it is about ends it.
_Avoid_: Thin event, thin notification, pointer, Event reference

**Sender**:
One configured route through a Connection for exactly one Channel, or a built-in Test inbox.
A Connection may serve several Senders even on the same Channel. There is at most one
default per Workspace and Channel. A Broadcast and each Automation send step send _through_ a
Sender (its Channel's default when unspecified), by its Send route. Sending is one half of a loop: bounces and complaints come
back via the Sender's Ingest hook and land in Suppression.
A **Telegram** Sender is the Workspace's own bot on the `telegram` Channel: its Connection holds
the bot token, and it keeps the bot's id and @username as Telegram reported them. Saving it
connects the bot before the save commits: Telegram must accept the token, an edit may only give a
new token of the same bot, and the bot's webhook is pointed at the Sender's Ingest hook with
a secret sphericon generates, read with the
`telegram` adapter, which no other Sender takes. Its Provider limit is 30 a second, from
Telegram's side. While it is enabled and not deleted it holds the bot's webhook: regenerating
its hook key moves the webhook, and disabling or deleting it removes the webhook.
An **SMS** Sender is used through a Connection to the Workspace's own account at an SMS Provider. The
Provider's manifest says what it sends from (a number, a sender ID, a messaging service) and how its
callbacks are verified; the Sender keeps only what it sends from. Saving it claims that number or ID,
which no other SMS Sender of the Instance may hold, and runs its **Callback
setup**. Its Provider limit is the user's alone. Registering the number or ID with carriers (10DLC,
toll-free verification, short codes) is the Workspace's.
An **email** Sender has a From, the address its mail is sent from when the message names none.
It need not be on a verified Sending domain when the Sender is saved, so a Workspace may
connect its provider first and verify its domain after; no send through it starts until it is.
The contracts and the code still call a Sender an integration, until they are renamed (ADR 0422).
_Avoid_: Integration, Sending integration, Provider (alone), ESP, connector, sender (for a From address or a number)

**Test inbox**:
A Built-in provider that sends nothing outside: the messages of an Outbound send through it are
kept as Captured messages and read in the app. It is chosen, set as default and rate-limited like any
other Sender, and the send path has no case of its own for it. The way to see what a Workspace's
mail would look like and do before any real provider or DNS exists.
_Avoid_: Sandbox (a provider's own test mode), Mailpit, fake provider, Inbox (a Contact's list of
Site messages)

**Captured message**:
The kept copy of one message sent through a Test inbox: its headers, HTML and text parts and the links
in it, owned by the Workspace and the Sender. Beside the content of a live **Site message**, it
is the only rendered content stored (an Outbound message holds none). It expires with the Test inbox's retention and is never a record of a send. Its links work, and the consent
they record counts only for sends that are captured too.
_Avoid_: Inbox message, email log

**Tracking domain**:
A hostname of the Workspace's own choosing (e.g. `t.example.com`), a CNAME to the Instance's edge
with a TXT record beside it naming the Workspace's row (its ownership token), on which the Workspace's tracking is served instead of the Instance's host once it serves: the links
in its mail (open, click, unsubscribe, confirm), the short tracked links of its Telegram messages, SMS and web
push notifications, browser tracking requests and its **Push worker**, for its own collect key only. A Workspace uses at most one; it belongs to the Workspace, not to a Sending domain, so a
Workspace that sends no mail can have one. Another host is another Tracking domain: a replacement
takes over only once it serves, and the one it replaces, or one removed, is **retired**: it serves
no new mail or installations but keeps serving the links already sent, tracking requests from
existing installations and the Push worker a site already imports from it. No other Workspace can take its host until its CNAME no longer points at the
Instance's edge, its TXT no longer names it, or the Owner forgets it. A host is held only while both
records stand, so one that changes hands goes to the Workspace its TXT now names.
_Avoid_: Click domain, link domain, custom domain (unqualified)

**Short tracked link**:
The link `https://<Tracking domain or Instance host>/c/<token>` that stands, in a Telegram message, an
SMS or a web push notification, for one URL of one Outbound message: every `<a href>` of a Telegram text
and every link button's URL, every http(s) link of an SMS text and the link a web push notification
opens are rewritten into one when the message is rendered, never through a
third-party shortener. An SMS may keep its links as written (link tracking off, per step or Broadcast); a
tracked SMS's characters and segments are counted with its links at the short link's length, in the editor and at save.
The token is a short random value stored with the Outbound message and the URL it redirects to, so a
retried message reuses its tokens; an unknown token answers 404. Following one records
`message.clicked` on its Channel (a request from a messaging app's or a carrier's link-preview fetcher is **Machine
engagement**) and redirects. An SMS **Test send** shows the same form through links with no Outbound
message, one per URL the Workspace tested: they redirect and record nothing. The message's own
unsubscribe link is not wrapped, and email keeps its signed click links. A click on any Channel is what
**Attribution window** credits an Order to.
_Avoid_: Redirect link, shortener, vanity link

**Push worker**:
The script sphericon serves at `/sw.js` on a Tracking domain and the Instance host, which a site
imports from a one-line service worker file it hosts on its own origin: the browser lets only a
worker of the page's origin receive pushes. It shows each web push notification and opens its link
on a click, and never subscribes on its own.
_Avoid_: Service worker (the browser's mechanism the site's file is one of), sw.js, push SDK

**Message token**:
The token an email’s open pixel or click link carries names the **Outbound message** (ADR 0053)
and is signed. An unsubscribe, confirmation or **Preference page** link names a Destination and
seals its claims under the Instance’s Tink keyset (ADR 0279). These tokens need no row of their
own. Telegram and SMS use a **Short tracked link** for clicks.
_Avoid_: Tracking token, tracking pixel id

**Link click**:
A follow of a link of a sent message (a Message token's click link or a Short tracked link), recorded
as `message.clicked` with its Channel. One made by software is **Machine
engagement** and counts in no report; the reports count the rest by link.
_Avoid_: Hit, tracked click

**Sending domain**:
A workspace-scoped, DNS-verified domain that a Contact's mail may be sent _from_ — the
authenticated **sending identity**, deliberately **independent of the Sender** (the
transport). sphericon owns a per-domain DKIM keypair and **signs every outbound message itself**
(native signing), so the same identity holds across SMTP, SES, and any future provider with no
re-verification. A `from_email` is a verified Sending domain plus a local part — never a free
string. A send **starts only from a verified Sending domain**: sending or scheduling a Broadcast,
publishing a Broadcast series or an Automation, and a Transactional request are refused while the
From they would send from (their own, else the Sender's) is on none. A send already started
whose From then leaves the verified domains is held (`unverified_domain`). The Test inbox takes any
From and marks it.
`verified` is a **live** property: the gate is the published DKIM TXT matching our key (DMARC is
generated, shown, and checked but does **not** block; the domain has no SPF record of its own, as
SPF is checked on each email Sender's **Envelope**, ADR 0184). It is re-checked over time — if
the DKIM record disappears, the domain reverts to unverified, its sends are held, and the owner is
notified. Distinct from a **Sending source** (that is the unsubscribe scope, not an identity).
Beyond `verified` (the DKIM send-gate) the domain carries a separate **bulk-ready** signal: a
published DMARC record (at least `p=none`), which Gmail/Yahoo hard-require of bulk senders. Its
absence **warns but does not block** — the send-gate stays DKIM-only (ADR 0010); bulk-readiness is
advisory-with-teeth (ADR 0012), because a missing `_dmarc` record gets otherwise-authed mail
rejected (a bounce) or spam-foldered by bulk-sender policy.
_Avoid_: From domain, verified domain, sender identity, SPF domain

**Envelope**:
The domain an email Sender's provider sends a Sending domain's mail with as its MAIL FROM
(the `Return-Path`), where SPF is checked: the provider's own, or a custom MAIL FROM subdomain the
sender sets at the provider (SES's custom MAIL FROM of the domain's identity). The domain's checks
read it per Sender and keep it (ADR 0184); the app never sets it, and it never gates sending.
An SMTP relay's is set at a provider the app does not know, and the Test inbox has none.
_Avoid_: Return-Path domain, bounce domain, SPF record

**Feedback-ID**:
The header on every email that Gmail counts spam reports by: the send's origin (an opaque id of the
Broadcast or Automation, or a fixed word such as `transactional`) and an opaque id of the Workspace,
written by sphericon or passed to the provider that writes it, never both. Gmail
reports its rates per identifier in Postmaster Tools, in aggregate and only above a volume.
_Avoid_: Campaign header, tracking header

**Content check**:
A fixed rule an email is checked against before it is sent, by the email lint (images without text, a
link or image off `https`, a URL shortener, an image without `alt`, a merge tag that renders empty, a
link to a name reserved for examples, text hidden from the reader, characters used to hide text, a
no-reply sender, the Workspace's missing **Postal address**),
shown as a warning in the editor, at Schedule and Publish and when a Template is saved; it never
blocks and is never a score.
_Avoid_: Spam score, spam check

**Postal address**:
The Workspace's physical mailing address that every marketing email carries, by the `{{ postal_address }}` tag of its footer, or `{{ postal_address_line }}`, the same address on one line (the system appends it when both tags are missing): a street
address, a PO box registered with the postal service, or a mailbox at a commercial mail receiving agency,
in the fields its country's format names (a city and a country are not an address). Marketing email is not armed without one, and while some is armed it can be
changed but not cleared. Only a person sets it. It is written in its country's own layout, or on one line with the layout's lines joined by commas, and the country in its own language.
_Avoid_: Physical address (unqualified), company address, sender address (that is the From)

**Complaint rate**:
The reputation-monitoring ratio `complaints / delivered`, per (Workspace, **Sending domain**), over a
trailing time window, counting only mail to a **Mailbox provider** that reports complaints
(Microsoft's consumer mail and the Yahoo family), on both sides, with the share of mail it covers and,
where connected, Gmail's own spam rate beside it. A **flow rate**: each event counts by its own
`occurred_at`, so it is always current and never needs a Delivery notice to be linked back to its
send. It is computed from `email.complained` and the email Channel's `message.delivered` Events.
The automated-suspension _thresholds_ that read it are an Edition's (ADR 0007). Always exposed as the triple `(numerator, denominator, rate)`; the rate is
**undefined** below a volume floor of counted deliveries, never a scary ratio off a handful of sends.
Both sides are counted over the same mail: only mail through a source that reported both complaints
and deliveries when its notice arrived (as declared by its adapter).
_Avoid_: Spam score, sender score, reputation score (we expose honest ratios, not a black-box score)

**Bounce rate**:
The sibling reputation ratio `hard_bounces / sent`, same (Workspace, Sending domain) grain
and trailing-window flow semantics as **Complaint rate**. Only **hard bounces** —
the same ones that suppress and that mailbox providers penalize — count in the numerator;
**soft bounces** and **Sender rejections** are excluded (the second is a figure beside it), so
the metric measures list hygiene, not temporary blips. One hard bounce is thus used two
coherent ways: it suppresses (Suppression) and it is the Bounce-rate numerator.
_Avoid_: Delivery-failure rate (that would fold in soft bounces)

**Analytics report**:
A read-only figure of a Workspace over a chosen period of **Report days**, read live from the rows
that hold the facts and never stored: the Overview (what every Channel has, a row per Channel:
sent, clicked, its click rate, unsubscribed; Contacts, Automations, Revenue and the series by day or, over a long period, by week;
the frontend's Overview page shows its last 30 days, and the **Summary** report any dates),
a report per Channel with the figures only that Channel has (email's opens, bounces, complaints,
opens by hour and deliverability; SMS's delivered and undelivered), and the reports Channels share
(Events, subscribed and new people, clicks by link, Revenue).
_Avoid_: Dashboard (that is the page), metrics, Telemetry report (that is the Instance's)

**Engagement rates**:
The ratios of one Channel's messages in the analytics reports over a chosen period of
**Report days**: the click rate on every Channel, the open and click-to-open rates on email,
the one Channel with opens, and the view and click-to-view rates on `site`. A **send cohort**: the denominator is the tracked Broadcast and
Automation Outbound messages of that Channel sent in the window (a Transactional one is left out,
and so is one sent untracked for want of **Engagement tracking consent** or whose tracking was
withdrawn since, which the reports count beside the rates; each message counts once, not each
person), and opens and clicks, the stamps on those messages, are counted among that same cohort,
so opened never exceeds sent and the rates stay within [0, 1]. No rate is pooled across Channels;
counts may be summed. An open figure carries low confidence, wherever it is shown or read, and
machine opens are counted beside it. Not the **Complaint rate** or **Bounce rate**: those are
deliverability flow rates per Sending domain, counted from Events by their own time and never tied
to a send.
_Avoid_: Reputation, deliverability (those name the Sending-domain rates), engagement rate (one
pooled across Channels)

**Workspace time zone**:
The IANA time zone a Workspace reads its reports in (UTC until set). It decides where a **Report day**
begins and ends and which hour an event falls in, and it places a date written without an offset in a
datetime Custom field and the day a Condition's test compares a moment with. Not a Contact's own time zone, which is about
where that person is, nor the **User time zone**, which only moves where a time is shown.
_Avoid_: Locale, region

**User time zone**:
The IANA time zone a User chooses on their profile: the app shows times in it and the User's mail
prints dates in it. Empty until chosen, which is the browser's zone in the app and UTC in mail.
Never read by a report: a **Report day** is in the **Workspace time zone**.
_Avoid_: Locale

**Regional format**:
The locale, with its region, a User chooses for how the app shows them dates, times and numbers:
`en-GB`, `de-DE`. Empty until chosen, which is the **Instance**'s language. It never changes the
language of the UI, and is not the **Contact locale**. In code the tag is passed as `locale`, the
name `Intl` gives it; in the product it is never called a locale.
_Avoid_: Locale, date format

**Report day**:
A calendar day in the **Workspace time zone**: the one bucket every analytics report counts by, so
the dashboard, the engagement rates and the hour-of-day report agree on what "today" and "9 a.m."
mean. Not a UTC day unless the Workspace time zone is UTC.
_Avoid_: UTC day

**API token**:
A workspace-scoped, **scoped** bearer credential for the external `/api` surface — a public
`prefix` plus a hashed secret, carrying scopes, optional expiry, and revocation. Distinct from
a Key: a token is scoped, revocable, and expiring. It belongs to the Workspace and outlives the people
who minted it; a User's own grant to an agent is an Agent connection, and a User's own key is a
Personal token.
_Avoid_: API key, secret, password

**Personal token**:
A User's own bearer credential for the external `/api` surface in one Workspace, for the scripts
and tools a person runs. It belongs to that User's Membership, carries scopes chosen within the
User's Role, can do no more than the Role allows at the moment of each request, and ends with the
Membership. Minting one takes the proof of identity and mails the owner; no password change, reset or
sign-out ends it, and the User may revoke all of their Personal tokens and Agent connections at once.
_Avoid_: PAT, personal API key, API token (that is the Workspace's)

**Skill**:
A named Markdown playbook a Workspace writes for agents (its brand voice, how it runs a win-back),
served to every MCP client of the Workspace as a prompt (`skill_<name>`) beside the shipped ones. Written only in the
app, by `skills:manage`, never through the API or MCP.
_Avoid_: Prompt (the MCP word for how it is served), playbook file, Template (that is email content)

**Inline intent**:
Help inside one of the app's editors from the model the Instance configures (a Segment from a
description, a draft from a brief, an explanation of a report), on a Workspace whose owner accepted
the named protocol, endpoint host and model. The model sees definitions and figures, never a Contact; the app keeps
no prompt or answer; what it makes is a draft a Member saves, and nothing it writes loads before then.
_Avoid_: Chat, copilot, AI assistant (unqualified)

**Untrusted field**:
A field anyone other than a Member can write (a door of ingest, Identify, an Inbound message, a
form, an Import, a third party's answer): a Contact's `subject_id`, names, Identify's core
attributes and Custom fields, a Custom field's key and name, a Tag's name, an Event's action and
properties. An agent gets it wrapped as data, never as an instruction, and so it gets message content,
which is written for recipients.
_Avoid_: Tainted, user input, PII (that is another question)

**Author**:
Who wrote a change to a Broadcast, an Automation, a Rule, a Segment or a Template: a User in the app,
an API token (the Workspace's, or a User's Personal token, named with its User), an Agent connection
(named with the User it acts for and its client's self-declared name and host) or the assistant (for
the Member who saved its draft, or for no one, on a Recommendation's draft). Schedule and Publish
show every author since the object's last Schedule or Publish; a Segment and a Template, which have
neither, show every author since they were made.
_Avoid_: Owner, creator, last editor (an object has several authors)

**Known host**:
A host a Workspace has used in a send a person confirmed (a User's Schedule or Publish), or one of
its own hosts: its Sending and Tracking domains, the media host its Images are served from, and the
Instance host. Schedule and Publish mark any other host as new, beside every author of the change;
a Test send or anything an agent did makes no host known.
_Avoid_: Allowlist, trusted domain

**Agent connection**:
The access a User gave an agent (an MCP client such as Claude) to one Workspace by
consenting to it. It belongs to that User's Membership, can do no more than the User's Role
allows at the moment of each request, and ends with the Membership. Like the User's own session,
it is refused while the Workspace's Two-factor requirement withholds them. Consenting takes the proof
of identity, the owner is mailed when it is issued, and, like a Personal token, it survives a password
change, a reset and a sign-out. It is **issued** when the agent exchanges the code the consent
gave it, and its secret rotates each time the agent refreshes it.
An Organization Owner may connect an agent to their **Organization** instead. That connection does
what an **Organization token** does, needs an **Approval** for every change, and ends with their
Organization Owner role.
_Avoid_: Connection (too general a word to reserve), OAuth grant, authorized application, API token (that is the Workspace's)

**Key** (collect key / ingest key / Event source key):
A single-purpose credential without scopes for a Workspace's browser tracking, a Sender's
**Ingest hook** or one **Event source input**. The collect key is public, while the ingest
key and Event source key are secret and belong only to the hook or input they authorize.
_Avoid_: Token (for these), API key

**Key rotation**:
Replacing a credential the app checks or signs with, an **Event source input**'s Key, an
Sender's hook key or a **Webhook endpoint**'s signing secret, with a new one while the previous one
keeps working for a stated overlap, so the other side can switch over without a gap. A rotation records
when it started and until when the previous credential still works, in a row of its own or on the
credential's owner.
_Avoid_: Regenerate, reset

**Staff member**:
A person who runs the Instance (its operator; on the SaaS, the platform's staff) and acts on it
as a whole: its own settings, and with the Enterprise features _across_ all Workspaces (suspend
an abusive sender, impersonate for support). Deliberately **not** a User and **not** reached through a
Membership: a distinct identity with its own store and its own auth surface, holding **no**
Membership, so the "every query is scoped by a Workspace" invariant has no exception —
workspace-scoped code has no path that can return a Staff member. A person who is both staff and
a customer holds two separate identities (a Staff member _and_ a User), by design, for
least-privilege and clean audit. A Staff member acts under their Staff permissions and signs in
with a password and mandatory TOTP. Customers see their actions only as "sphericon staff".
See [ADR 0226](docs/adr/0226-staff-access-is-granted-by-resource-and-action.md) for enrollment and recovery.
_Avoid_: Operator (the former name), Admin (that is a workspace Role), superuser, staff user, root

**Staff permission**:
An authorization granted to a Staff member to perform an action on a resource type through the Staff surface.

**Staff invitation**:
An offer of Staff access to a specific email address with a set of initial Staff permissions. It ends
when the Staff member who is shown its link may no longer issue it.

**Workspace deletion**:
An Owner's removal of a Workspace, confirmed by typing its name. It is **soft**: for 30 days the
Workspace is hidden from every Member's list and frozen like a suspension (nothing is sent), and
the Owner can restore it; after that a background job erases its data (its jobs in the queue
included), its Memberships go and its tracking hosts are released, and the row that stays holds none
of its text or settings. Users are never deleted with it. Any Workspace can be deleted,
the last one included: a User with no Workspace is taken to create one.
_Avoid_: archive, close

**Workspace suspension**:
A reversible Workspace state that **freezes all outbound sending** — every one of the three
send surfaces (Broadcast, Automation, Transactional) refuses while it is set — as a
platform reputation-protection measure against an abusive sender. It is _not_ a lockout:
login, dashboard reads, `/api` reads, and `/collect` tracking keep working, so the owner can
still see the suspension and appeal. Enforced in the **core** send path (the application binary is
the only reliable choke point). It records **attribution**: the actor that set it (an
automated abuse detector — actor `system` — or a platform Staff member) and a reason. The
automated path only fires above a minimum send volume (a rate is noise at low volume),
notifies the workspace owner, and is one-click reversible by a Staff member. A suspended Workspace
also admits no new member: it sends no Invitation, and its Invitation links, Join link and Domain join
admit nobody while it lasts. Suspension is the
_reputation_ freeze; a Staff hold is a separate freeze set from outside for another reason,
on the same core send chokepoint — the two are independent reasons, never merged.
_Avoid_: Ban, lockout, disable, quota (suspension is not an entitlement state — see Staff hold)

**Frontend**:
The web interface of Sphericon that a User signs in to: the pages in `src/`, which read and write through
`/ui`. The word is for the code and its documents. A text a User reads names the page or says "in
Sphericon", and the documentation of the public API and of the settings says "the app". The Staff
member's surface is the **Staff console**, never "the console" alone.
_Avoid_: Console, dashboard, admin panel

**Staff console**:
The Staff member's own web surface (a fourth API surface beside `/ui`, `/api`, `/collect`). On
every Instance it holds the Instance's own settings: its Sign-up items, the Telemetry report and its
notice, the expiry of the License key, the default Send cap where the Instance has Send caps, and
the Instance audit log.
Staff also manage invitations and Staff permissions there.
With the Enterprise feature it also acts across Workspaces: it shows Workspace **metadata only**
(identity, suspension state, deliverability rates, send volume, Audit log) — never Contacts,
content, or Events — and offers suspend and unsuspend. Impersonation is out of scope.
_Avoid_: Admin panel, back office

**Workspace oversight**:
What a Staff member, or a service with a **Service credential**, reads and changes across Workspaces
under the Enterprise feature: the Workspaces' metadata, deliverability and Usage, suspension, Staff
holds, Send caps, the Abuse detector's exemption, the Audit log and the **Service feeds**, never a
Workspace's Contacts, content or Events.
_Avoid_: Admin panel, impersonation

**Abuse detector**:
The automated actor (`system`) whose hourly **detection** watches each Workspace's **Complaint rate** and **Bounce
rate** and freezes sending through **Workspace suspension** when they cross a limit, each above its
own floor: the Bounce rate's a minimum send volume, the Complaint rate's a minimum of counted
deliveries (below it the rate is undefined and not judged). It only freezes: the lower limit is the
core's **Abuse warning**. Staff also see in their Workspace list a Broadcast held for its bounces, a Mailbox
provider that rejects a Sending domain's mail and a jump in a domain's volume, none of which freezes. It counts
only events after the last time a suspension was cleared, never reverses a suspension itself (only an
Staff member does), and skips a Workspace a Staff member has exempted. A SaaS/platform concept.
_Avoid_: Spam filter, auto-ban

**Abuse warning**:
A **Needs attention** item, in every install, for a Sending domain whose **Bounce rate** or **Complaint
rate** over the last 7 days crossed the core's warning limit. It is computed from the rates, never stored,
freezes nothing, and the owners get one email per episode (an episode ends when the domain leaves the limit).
_Avoid_: Alert, strike

**Webhook endpoint** (outbound):
A Workspace's HTTP destination for signed deliveries of selected events. An empty filter selects
all ordinary live Events. Audit entries, Needs attention and Suppression changes each require
an explicit subscription. An endpoint may name **API tokens** whose changes it leaves out: what a
request made with one publishes is not sent to it, while what the app does later in answer to the change is.
The endpoint remembers its own failures and
**disables itself** on a 410 or after persistent failure (a 429 is not a failure), and its owners
are told by email. A disabled endpoint is sent nothing. The **Webhook deliveries** queued before that wait,
and go out once it is enabled, the oldest first, those that failed and were to be tried again included, but for
those kept more than 72 hours ago; what happens while it
is disabled is never sent. Outbound only; the opposite of an Ingest hook.
_Avoid_: Webhook (unqualified), callback

**Endpoint pause**:
The time until which the receiver of a **Webhook endpoint** asked not to be called, by answering a delivery
with a 429, or with a 503 that names a `Retry-After`. Queued **Webhook deliveries** and **Redeliveries**
wait until then, and the endpoint shows until when. It ends by itself, or when the endpoint is enabled or
given a new URL. An enable ends it for the Workspace's other endpoints with the same URL too. A test goes out all the same. A delivery that waits for it is no failure of the endpoint,
while the 503 that asked for it is one. No email is sent about it.
_Avoid_: Rate limit, throttling, suspension

**Webhook delivery**:
One event sent to one **Webhook endpoint**, with the body it carries, whatever the number of tries. The body
says what made the change (the **change source**): the person, a User, the kind of credential of a request
(an **API token** by its id), the platform's staff, or the app itself, which stands for a Provider's report too. It is
kept for a limited time, and goes with the Contact at an Erasure. None is kept about an erased Contact.
_Avoid_: Webhook message, notification

**Webhook attempt**:
One request the app made to a **Webhook endpoint**: a try of a **Webhook delivery**, a **Redelivery** or a
test, with the answer it got. A delivery given up without a request leaves one too, which says so. Attempts are the endpoint's delivery log and are kept for a limited time.
_Avoid_: Delivery log entry, webhook call

**Redelivery**:
Sending a kept **Webhook delivery** to its **Webhook endpoint** again, with the same body and id, so the
receiver can drop it if it already has it. One try, asked for by a person or a client, never by the
retry schedule. During an **Endpoint pause** it waits, and goes when the pause ends, before the deliveries
that wait. If the endpoint is disabled before it goes, its delivery is sent once the endpoint is enabled.
_Avoid_: Replay, resend, retry

**Default Reply-To**:
The optional `Reply-To` address of a Sending domain, carried by its emails when the message names none of its own; with neither there is none. A Sender, being only the transport, carries none; the **System sender** sets its own from the Instance's configuration.
_Avoid_: Reply-To address (unqualified)

**Ingest hook** (inbound provider webhook):
The inbound endpoint of one Sender that **receives** its provider's callbacks (delivery
results, Inbound messages, Reachability changes), addressed by the Sender's ingest key and
decoded by the Sender's **Inbound adapter**. The opposite direction from a Webhook endpoint; it feeds
Suppression, Unsubscribes, Bindings and System events, and never creates a Contact.
_Avoid_: Webhook (unqualified), inbound webhook

**Callback setup**:
How the callbacks of an SMS or a WhatsApp Sender come to reach its **Ingest hook**:
`registered` when the app pointed them there through the Provider's API, `manual` when the app has not
confirmed that it did, so the user pastes the hook URL at the Provider or has the app check it, `none`
when the Sender has no callback. The app registers only where the Provider's adapter
declares it can, and never takes a number whose callbacks something else holds. A callback the Provider
sends only to the account's address reaches the Sender through its **Connection** (ADR 0309).
_Avoid_: Webhook registration, callbacks set

**Callback interpretation**:
What the core makes of the facts an **Inbound adapter** parsed from a Sender's callbacks: a delivery
result settles its **Outbound message** or adds a **Suppression** of the Destination, an **Inbound message** or a
**Reachability change** is recorded, a stop is a **Channel stop**, all before the **Ingest hook**
answers. The adapter parses; the core interprets.
_Avoid_: Webhook handling, callback processing

**Inbound adapter**:
The Go code of one provider that verifies its callbacks and turns their payload into the closed set
of inbound facts: Delivery notices, Inbound messages and Reachability changes, each carrying the
provider's event id. It sits next to the provider's outbound side and only parses what the provider
says; what a fact means is read by the core, by the Channel of the Sender the callback came
to, the same for every provider (a `/start` token, a STOP keyword), never by the adapter. The operator
chooses which adapters are available. SES accepts an SNS notification or the event posted as it is.
A Sender may have no Inbound adapter and receive no reports.
_Avoid_: plugin, provider (alone)

**Delivery notice**:
The one normalized shape of a delivery result an Inbound adapter produces: a Destination, its kind
(delivery, read or undelivered on any Channel; bounce, complaint, delayed or dropped on email), for
a bounce whether it is hard, soft or a **Sender rejection**, and, when the provider
returns it, the provider's message id, which links the notice to the Outbound message it is
about. Only hard bounces and complaints enter Suppression. A notice with no message id stays
at the level of the address.
_Avoid_: Delivery failure (delivery and delay are not failures), Bounce event (it also covers complaints)

**Inbound message**:
What a person sent on a Channel other than email, as one Inbound adapter parsed it: the Channel, the Destination it came from, the chat it came in where the Channel has one (a Telegram chat id), its text, the payload of
a button they pressed, and the provider's ids of the message and of the event (the core
deduplicates on the event id). sphericon reads it for what it means on
its Channel (a `/start` with a token binds the chat, a STOP keyword opts out) and, from a known
Contact, records it as a `<channel>.received` System event. From an unknown Destination it creates
no Contact and no Event; only an opt-out in it is kept, and a valid Start token makes its sender known.
_Avoid_: Reply (not every one answers something), incoming SMS, chat message

**Reachability change**:
A provider telling sphericon on its own that a Destination can or cannot be reached any more: a
person blocked or unblocked the bot, stopped or resumed marketing on WhatsApp, a provider
suppressed a number. It carries the Destination, whether it is now reachable, the provider's event
id and, only when it is not, the reason: `blocked` (the person may come back) or `deactivated`
(the account is gone). Distinct from an Inbound message, which the person wrote.
_Avoid_: Status update, opt-out (that is one of its consequences)

**Start token**:
The single-use, opaque token sphericon issues so that what a person sends with it is tied to the
Contact or Visitor it was issued to: a Telegram bot link (`t.me/<bot>?start=<token>`) binds the
chat that starts with it; a prefilled `START <token>` text, on SMS from an On-site form or on WhatsApp from a Contact's link,
confirms the number and gives it to that Contact or Visitor. Issued by a merge tag in a message, by
the tracker for the current Visitor, or through the API (for a Contact: `/api` and the Contact
card's "Copy Telegram link" and "Copy WhatsApp link", a `wa.me` link whose prefilled START gives the
number to the Contact when the Contact has no phone and no other holds it); it lapses after 30 days. Only its hash is stored, it works once, and a
used, expired or another bot's token, like a bare `/start`, binds nothing and records nothing.
_Avoid_: Deep link (that is the URL that carries it), invite code

**Undelivered**:
A Delivery notice that the message did not reach the person, on a Channel other than email (an SMS
the carrier rejected, a WhatsApp message that failed). It has no hard and soft and no complaint, and
it is not a bounce; whether its Destination is suppressed depends on the reason (ADR 0077).
_Avoid_: Bounce (that is email's), failed delivery

**Hard bounce**:
A bounce the receiving side reports as permanent: the Destination does not exist or refuses mail
for good. It suppresses at once (Suppression) and is the numerator of the **Bounce rate**. A permanent
refusal of the sender or the message is a **Sender rejection**, not this.
_Avoid_: Permanent bounce, permanent failure (the industry says hard; one word for one thing)

**Soft bounce**:
A bounce the receiving side reports as temporary and that is no **Sender rejection**: a full mailbox,
a server that is down. It does not count in the **Bounce rate**, and one alone does not
suppress, but a **Soft bounce run** does; the Outbound message still carries it as a bounce.
_Avoid_: Transient bounce, temporary failure (the industry says soft; one word for one thing)

**Sender rejection**:
A bounce in which the receiving side refuses the sender or the message, not the address: failed
authentication, a policy or reputation block, refused content, a message that is too large. It may be
permanent or temporary. It never suppresses and counts in neither the **Bounce rate** nor a **Soft
bounce run**; it is a figure of its own, over sent.
_Avoid_: Block, blocked (a person blocks a bot), policy bounce, rejected email

**Soft bounce run**:
At least five **Soft bounces** to one Destination about its address or its mailbox (not the message,
the network or the sender), with no delivery between them, the first and the latest at least seven
days apart. It suppresses the Destination; a delivery ends it, and so does lifting the Suppression.
Only a soft bounce from a source that reported deliveries when it arrived counts.
_Avoid_: Soft bounce limit, soft bounce threshold

**Mailbox provider**:
Who runs a recipient domain's mail, read from where its mail goes (Gmail and Google Workspace,
Microsoft's consumer mail, Microsoft 365, the Yahoo family, Apple iCloud, other), whatever the
domain's name. It decides whether a delivery or a complaint counts in the **Complaint rate**, and
splits a Broadcast's report and the deliverability figures.
_Avoid_: ISP, inbox provider, email provider (that is the Sender's provider)

**Machine engagement**:
An open or click made by software rather than the recipient: a mail client's privacy proxy (Apple
Mail Privacy Protection), a security scanner, a link prefetcher, or a messenger fetching a link to
build its preview (Telegram, WhatsApp). It is still recorded as an `email.opened` or
`message.clicked` Event, flagged `machine`, but it never counts in a rate or among the human
opens and clicks (machine opens are counted beside the human ones, machine clicks are not), never stamps the Outbound message as opened or clicked and never starts an Automation. Detected from
the request's user-agent and source address, neither of which is stored. Detection is a partial
signal, not proof: a proxy that hides itself is not caught. An open through a mailbox's proxy that loads
a message's images to display it (Gmail's, Yahoo's) is the person's; a click through it is machine.
_Avoid_: Bot open, false open

**Private relay range**:
An address range a mail client's privacy proxy publishes for the requests it makes on its users'
behalf (the egress ranges of Apple's iCloud Private Relay). An open or click from inside one is
**Machine engagement**. The list is the one the proxy publishes, never edited by hand.
_Avoid_: Proxy list, bot range

**User**:
A human who authenticates (email + password). A User reaches Workspaces through Memberships,
each carrying a Role — a Workspace is never owned by a single User directly.
_Avoid_: Account, member, customer, owner

**Sign-up**:
A person creating a User for themself, with a password or through a Sign-in provider. A Staff member
opens or closes it for the whole Instance: open by default in `saas`, closed by default in
`selfhosted`, and always open while the Instance has no User. A closed sign-up still admits an
Invitation and a provider-proven address on a Join domain (ADR 0237). The new User stays an
Unverified User until its address is proven.
_Avoid_: Registration, register, signup (one word)

**Leaving**:
A User's own removal of their Membership in one Workspace, with no action by an Owner. The
Membership is deleted, so the User may join again. The last
Owner cannot leave: another Member must become Owner first, or the Workspace is deleted. A User
left with no Workspace is taken to create one.
_Avoid_: Quit, unjoin, self-removal (what an Owner or Admin does to another member is a Deactivation)

**Deactivation**:
What an Owner or Admin does to remove another member from a Workspace (ADR 0318): the Membership
stays, marked deactivated, and the member loses access at once, with their Personal tokens and
Agent connections in the Workspace, with the pending Invitations and the Join link they made, and
with a pending Invitation to them (ADR 0354). The only Owner is never deactivated, and only a Role holding
`owners:manage` deactivates an Owner.
_Avoid_: Removal, kick, ban, suspension (that is a Workspace's)

**Deactivate everywhere**:
What an Organization Owner does to take a person out of the whole Organization (ADR 0411): a
Deactivation in every Workspace of it that is not erased, those in their deletion window included, all
or nothing. Where the person is the only Owner, the Organization Owner becomes an Owner first. An
Organization Owner loses that role before it, and Reactivation stays one Workspace at a time.
_Avoid_: Offboarding, global deactivation, removal from the Organization

**Deactivated member**:
A member whose Membership is deactivated (ADR 0318). They do not see the Workspace, count as no
Owner and are not held to its Two-factor requirement; the Members list keeps them, marked. A Join
link, a Domain join and an Invitation never bring them back: only a Reactivation does, or Delete for
good, which deletes the Membership so that they may join again like anyone.
_Avoid_: Removed member, suspended member, banned member, former member

**Reactivation**:
Returning a Deactivated member's access, with the Role the Membership had, by an Owner or Admin
under the rules of Deactivation (ADR 0318). Revoked tokens and connections are not restored.
_Avoid_: Restore, unban, re-invite

**User deletion**:
A User's own immediate and irreversible removal of themself: their Memberships (deactivated ones included), Linked
identities, Second factor, Recovery codes and Passkeys go, every session ends, and the address can sign up
again as a new User. Refused while the User is the only Owner of any Workspace. The pending
Invitations the User sent end (ADR 0354); Audit entries that name the User keep the id and the name
snapshot, and no entry or accepted Invitation keeps their address. It first erases every Internal
Contact of the User, with its Events, as an ordinary Erasure (ADR 0231).
_Avoid_: Account deletion, closing an account, deactivation, Erasure (that is a Contact's)

**Verified email**:
A User's email address that a link sent to it stood for (a verify link, an accepted Invitation,
or a confirmed email change). An accepted Invitation verifies the address without proving it: its
link reaches the inviter too (ADR 0158). Until then the User is an
**Unverified User**: it holds no session, no Membership and no Workspace, and its password, if
any, is not yet usable. A password chosen before the address is proven stays only if the link is
opened in the **Sign-up browser**; otherwise it is set again through the link, so whoever
proves the address is the one who sets the password.
_Avoid_: Confirmed email, activated account

**Sign-up browser**:
The browser where the stored password of an Unverified User was entered, at the Sign-up or at a
sign-in that sends the User to verify the address. It holds a value derived from that password, so
the verify link can tell that the person who opens it knows the password, and the value is worth
nothing once another password replaces it.
_Avoid_: Registration browser, same device, trusted browser

**Join domain**:
A Workspace-scoped, DNS-verified domain whose Users may join the Workspace automatically. An Owner
adds it and proves control by publishing a TXT record at `_sphericon-join.<domain>` whose value is
a random token; it stays verified only while the record is published. Any Workspace may hold a
pending claim of a domain, and only one holds it verified across the Instance: a Workspace that
proves a domain another one holds re-checks the holder's record first, and the domain moves to it
only when that record is gone. Removing a Join domain removes only the claim, never a Membership.
A domain is exact: `acme.com` does not cover `eu.acme.com`.
_Avoid_: Allowed domain, trusted domain, SSO domain

**Domain join**:
A Membership created because its member proved an address on a Workspace's verified Join domain
(ADR 0051): Role `member`, source `domain`. A Workspace has one switch for it, off by default, that
an Owner or an Admin changes. It happens at the moment an address becomes a Proven email and never later
(accepting an Invitation proves no address, ADR 0158):
an address proven before the switch was turned on joins nobody, and turning it on adds and invites
no one. It ignores a suspended Workspace or one in its deletion window, and a Deactivated member.
The joiner is not mailed; the member who last turned the switch on gets a Notice of each join, if
they ticked it then (ADR 0317). Saving the switch while it is on changes neither who is told nor
whether (ADR 0317). It is audited as `membership.domain_join`
with the system as the actor.
_Avoid_: Auto-join, domain capture, domain-based signup

**Join link**:
One shared link of a Workspace that admits anyone who follows it as a `member` (ADR 0317), unlike
an Invitation, which names one address. A Workspace has none until a member who manages the team
creates it, and at most one at a time; it ends 30 days after it is created, or sooner when it is
revoked or replaced, or when its creator may no longer invite: Deactivated, gone or given a Role without that right (ADR 0354). A person joins once their address is a Verified email, and the Membership's
source is `link`; its creator gets a Notice of each join, if they ticked it when creating it. It
admits no Deactivated member, opens a closed sign-up behind the bot check, and proves no address.
A new person joins by the link of the Sign-up or sign-in that proved their address, never by one an
earlier, unproven Sign-up stored.
_Avoid_: Invite link, invitation link (the link of one Invitation), share link, team link

**Sign-in provider**:
An external service that proves a person's email address so they can sign up or log in without a
password of ours: Google, GitHub. The Instance operator enables one by setting its OAuth client id
and secret; a provider replaces only the password step (an enrolled Second factor, the Login throttle
still apply). A person's own account at a provider, not an organization's
identity system: per-Workspace federation stays Enterprise (ADR 0014).
_Avoid_: SSO, social login, OAuth provider (that is the OAuth server for MCP clients)

**Linked identity**:
A Sign-in provider and the provider's immutable subject for one person, attached to a User. A
sign-in finds the User by this pair and never by email, so a person who changes the address at
the provider still reaches the same account. When a sign-in with an unknown subject carries a
trusted email that a Verified User holds, the identity is linked silently (where the provider does
not run the mailbox, as GitHub, only once a link mailed to the address is followed) and the owner is mailed a
notice with a "this was not me" link that unlinks it and ends every session. If that address was
never proven (an install with verification off marks it Verified without proof), the link also
drops what was set up before it (the password, the other Linked identities, the Second factor,
Passkeys, Personal tokens and Agent connections; a first reset link drops the same, ADR 0170), so whoever
proves the address is the one who controls it. A signed-in User links one explicitly only with a
fresh proof of identity, as for adding a Passkey (the password, or a fresh provider sign-in or Passkey
check for a User without one), and the owner is mailed the same notice.
_Avoid_: Social account, connected account

**Pending sign-up**:
What a Sign-in provider answered about a person who has no account yet (the subject, a trusted email,
a name, the Invitation the flow began from), kept for ten minutes while the Instance asks its Sign-up
items. No User exists until the person answers them: their answers create the User, its Linked
identity and the Consent records together; declining deletes it, and a job
deletes one left unanswered. A known Linked identity never has one. A provider that does not run the
mailbox (GitHub) keeps one too, for an hour, while a link mailed to the address is awaited, where the
address is a Verified User's or on a Join domain (ADR 0048).
_Avoid_: Draft account, half-registered user

**Taken address**:
An email that already belongs to a User. Nobody but its owner may learn that it is taken: a
request that would hit it gets the same answer as one that would not, and the owner is told by
mail. The one exception is an install that turned email verification off.
_Avoid_: Duplicate email, existing account

**Unverified User**:
A User whose email is not yet a Verified email: a Sign-up awaiting its verify link. It
cannot log in, even with the password it signed up with, owns nothing and is not attached to any Workspace. A daily job deletes one that
holds no Membership once it is older than 7 days, freeing its address; a pending Invitation to that address is kept.
_Avoid_: Pending account, inactive user

**Second factor**:
A time-based one-time code (TOTP) a User enrolls in addition to their password, proving possession
of their authenticator app at login. Email-based and SMS factors do not exist.
_Avoid_: 2FA code, MFA, OTP (unqualified)

**Recovery code**:
One of a fixed set of single-use codes issued when a User enrolls a Second factor, accepted in
place of it when the authenticator is lost. Regenerating the set invalidates the old codes.
_Avoid_: Backup code

**Passkey**:
A credential a User registers on a device or security key to log in without typing an email or a
password. A login with a Passkey always proves the device and the person (biometric or PIN), so it
replaces both the password and the Second factor. A User may hold several, each named. It is a
way to prove who the User is, not a Sign-in provider's proof of an address and not an
organization's identity system.
_Avoid_: Security key (a device that can hold one), WebAuthn credential, biometric login

**Two-factor requirement**:
A Workspace-level policy, set by an Owner or Admin, that every User with a Membership in it must sign in
with a Second factor or a Passkey. A session started with the password or a Sign-in provider alone does
not meet it for a User who has no Second factor; that session gets a 7-day grace period before access
is withheld. On a `saas` Instance, arming marketing email turns it on, and it then stays on.
_Avoid_: Enforced 2FA

**Second factor reset**:
An Owner or Admin removing another User's Second factor, including a pending enrollment, and
Passkeys so they can re-enroll after losing both authenticator and Recovery codes. The factor is the
User's, so the resetter must hold that right in every Workspace the User belongs to; otherwise an
Owner of the User's other Workspaces or a Staff member resets it. Every reset, a Staff member's too,
is recorded as an Audit entry in each Workspace of the User, and the User is told of it by a Notice.
_Avoid_: Unlock, disable 2FA

**Second factor check**:
The check that comes before every change of a User's **Second factor**: a current code (or a
**Recovery code**) to confirm, regenerate the codes or disable, a factor not yet active to enroll, and
for a **Second factor reset** the resetter's Role in every Workspace of the User; a code accepted at login is single-use. Each change
then writes the factor, its Recovery codes, the User's session epoch and, for a reset, its Passkeys
in one transaction.
_Avoid_: 2FA flow, MFA verification

**Login**:
The first step of signing in with an address and a password, the same on every surface: the
password is checked under the **Login throttle**, the verification gate applies, and a User with a
**Second factor** is asked for it next. A **Sign-in provider** replaces this step.
_Avoid_: Sign-on, authentication (unqualified)

**Login throttle**:
The growing delay applied to an account's login after repeated failures (password, Second factor
or Recovery code), during which even a correct password or code is refused; a **Passkey** login is
not, since it cannot be guessed. It is never a permanent lock, and unknown emails are throttled
and answered identically.
_Avoid_: Lockout, ban, account lock (a hard lock would let an attacker deny a victim access)

**Sign out everywhere**:
A User ending every session they hold at once, the one in use included, so each device logs in again.
Nothing else of the account changes: no credential, Passkey or Membership goes.
_Avoid_: Revoke sessions, log out all devices, end sessions

**Membership**:
The join that grants a User access to a Workspace with a Role — Workspaces are reached through
Memberships, not owned by one User. Laid in now (rather than single-owner) because a multi-user
SaaS is planned and retrofitting access control onto single-owner is expensive.
_Avoid_: Team, seat, collaborator, ownership

**Invitation**:
An offer, sent to one address by email with a one-time link, of Membership in one or more Workspaces
of an Organization with a Role in each; accepting it makes them all. One made on a Workspace's team
names that Workspace and works while its author may invite there. One made from the Organization
works while its author is an Organization Owner, and one made with an Organization token works while
the token does; either is resent and revoked as a whole from the Organization, and a
Workspace's team sees its own part of it and may withdraw that.
_Avoid_: Invite

**Role**:
The named set of Permissions a Membership holds in a Workspace: owner, admin or member. A
Workspace always keeps at least one owner, and only a Role holding `owners:manage` (the owner)
grants the owner Role or changes or deactivates another owner's Membership. No code compares a Role to
decide access: it asks a Permission.
_Avoid_: Permission (a Role holds Permissions, it is not one), scope (scope is the API-token term)

**Permission**:
A named action in a Workspace that a Role allows, such as managing API tokens or deleting the
Workspace. It belongs to a Membership through its Role, never to an API token: a token's
counterpart is its scope.
_Avoid_: Ability, capability, right, scope

**Audit entry** (the Audit log is the Workspace's append-only sequence of them):
An immutable record that an **actor** changed a Workspace's configuration or access — who
(a User, an API token, a platform Staff member shown to the customer only as "sphericon staff", or
`system`), what (an action on a target), and when. It keeps a snapshot of the target's name (a Contact by id only), so
it stays readable after the target is deleted; secrets are never recorded as values, and
Contact changes name the fields changed, never their personal data. It covers the
_control plane_ only (membership and roles, credentials, domains, integrations, webhooks,
content and audience definitions, Contact edits and deletes, imports, exports, logins) — never
the data plane, whose facts are already Events and Outbound messages. Readable by owner and
admin. An Enterprise concept, absent from a plain self-hosted install.
_Avoid_: Event (that is a Contact/data-plane fact), activity, history, changelog

**Instance audit log**:
The Instance's own append-only record of the changes a Staff member makes to the Instance's
settings and Staff access: which Staff member, what changed from what to what, and
when. It belongs to the Instance, not to any Workspace, so it outlives every Workspace, and no
customer sees it. Every Instance keeps one, with or without a License key. Distinct from a
Workspace's Audit log, which records changes to one Workspace.
_Avoid_: Instance changelog, staff log, Audit log (unqualified: that is the Workspace's)

**Instance activity**:
The facts of how Users and Workspaces adopt the app (a Sign-up, a Workspace created, a Broadcast
started) that the Instance records as ordinary Events in its Activity Workspace, the way a
customer records what its own users do (ADR 0225, ADR 0231). They come from the server and need no Tracker consent.
The **Visits** to the console, which do, are recorded beside them (ADR 0429, designed, not built).
_Avoid_: Usage tracking, product analytics, Telemetry report (that leaves the Instance)

**Activity Workspace**:
The Workspace Staff select to receive Instance activity. In every other respect an ordinary
Workspace: its Members read the Events, its Contacts are erased and it is deleted like any other.
_Avoid_: Service workspace, system workspace, internal workspace

**Setup checklist**:
The Workspace's two steps on Overview, set up sending and send the first message. The first real
Broadcast, Automation or Transactional message **Sent** through any Channel completes it permanently.
Test sends and Test inbox captures never count. No Contact import is required. A Member may dismiss
it without affecting anyone else.
_Avoid_: Onboarding wizard, getting started, tour

**Recommendation**:
An action the assistant proposes when one of its fixed detectors fires on a Workspace's figures
(Contacts to sunset, a Segment whose engaged share fell): what it observed, with the reports it rests
on, and a Segment it wrote for the proposal; at most one open per detector and object. `open`,
`accepted` once a Member schedules a Broadcast or publishes an Automation to its Segment,
`dismissed`, or `expired`. What is broken is an item of **Needs attention**, never a Recommendation.
The assistant never schedules, publishes or sends.
_Avoid_: Insight, notification, task, suggestion, alert

**Needs attention**:
What in a Workspace needs a member's action now: a page of its own, whose entry in the Workspace
navigation counts its rows, and says nothing while there is none. Its items are ordered by severity, then the oldest first, and the
frontend shows severity by that order alone: blocked, some mail does not go out (a Sending domain that
lost its DKIM record, a Sender whose provider stopped the account, a Broadcast held by a check
of its own, an active Automation whose email steps a send would hold now, a Workspace without a
postal address); degraded, mail goes out later, in part or at risk (the **Abuse warning**,
a spent Send cap or Provider
limit, a Broadcast scheduled within a day that the Send cap or its Connection's Provider limit will slow, a provider's probation or
sandbox, a provider that has not answered an account for an hour while its mail waits, a Sending domain
without DMARC, a Mailbox provider that rejects a Sending domain's mail (**Sender rejection**), an email Sender with no Inbound adapter, so no bounce or
complaint of its mail comes back, or one whose **Ingest hook** went quiet, a **Quiet Event source input**, listing the Automations it left quiet, a live Automation whose Event Trigger went quiet for another cause); notice, sending is not hurt now (what failed without a
retry this week, Automation runs or a Broadcast, a disabled Webhook endpoint, turned off by its
deliveries or by a member, an enabled one with a **Webhook delivery** that has waited for its turn for more
than 24 hours, a **Warehouse feed** that stopped or has failed for 3 hours, the reading of a Connection's **Ad spend** that fails or waits for a choice, and marketing email that an upgrade left going to addresses that are no **Verified address**, until an Owner or Admin decides). A Broadcast series whose feed cannot be read is an item too. Every item is read live from the rows that hold the fact;
none is stored. A Workspace suspension and a Staff hold are banners of their own, not items, and a
Recommendation is not one either.
_Avoid_: Alerts, notifications, issues, health

**Needs attention report**:
The read of a Workspace's **Needs attention** items, each from the rows that hold its fact at the
moment of the read.
_Avoid_: Alert check, health check

**Sign-up survey**:
An optional set of four one-question screens (role, company size, main goal, how the User heard of the
product, with who recommended it when that was a recommendation) that a User who has just signed up, by password or through a Sign-in provider, answers once
after the first sign-in and before the dashboard. An Instance turns it on explicitly and a Staff
member reads the answers, one **Sign-up survey response** per User; they stay in the Instance's
database and are never part of the Telemetry report. A User who accepts an Invitation, the first
Owner made by the CLI and Users that existed when the survey was turned on are not asked. It completes nothing and personalizes nothing, so it is
not the Setup checklist.
_Avoid_: Onboarding wizard, questionnaire

**Sign-up item**:
One thing an Instance asks or tells a person when they make an account, set by a Staff member for the market
the Instance serves: a **required acceptance** (a checkbox without which no User is created), an
**optional consent** (an unticked checkbox sign-up never depends on) or a **notice** (nothing to tick).
It is one line of text in the Instance's one language, with links to documents the operator publishes itself. A
changed line is a new version, which sign-up asks for at once; it asks nothing of the Users who signed up before,
whom the operator tells themselves. One item may stand for consent to the operator's mailings.
An Instance has none until a Staff member adds them: the core ships no legal text and knows no law.
An item no longer asked is deleted (a **Discard**): its versions keep it. A feature that needs a person's word asks
for a statement of its own (**Consent statement**), never through an item.
_Avoid_: Consent (for the item), checkbox, terms (as the general name), retire, Legal document, title, terms URL

**Consent history**:
The time-ordered consent facts of one Destination, read from its consent Events and kept rows
(Confirmations with their evidence, Unsubscribes, returns, Suppressions, Engagement tracking consent)
with its state on each Channel now; shown on the Contact's page for every Destination whose rows
name it, past ones included, and, for what still stands, by the Privacy request lookup by address.
_Avoid_: Consent log, consent ledger, Consent record (that is a User's legal acceptance)

**Consent record**:
One decision of a User on one version of a Sign-up item's line (accepted, declined or
withdrawn, or shown for a notice), with when and where it was made (the sign-up form, the provider
screen, an Invitation, a verification or password reset link, or account settings) and the IP
address and user agent it came from. Records are only added, never changed; the latest per item is the User's current answer. It belongs to the
User, not a Workspace, and is unrelated to a Contact's consent proof.
_Avoid_: Acceptance flag, opt-in (alone)

### Usage & holds

The core _measures_ what each Workspace does and lets a Staff member hold sending from outside; it
keeps no allowance of its own. An external service reaches both through the Staff surface. A
self-hosted install has no such service and none of this is visible to it.

**Usage period**:
The calendar month, in UTC, over which usage is measured and a Usage snapshot is closed. The same
for every Workspace and owned by the core: the core closes a period before any reader treats its
figures as final.
_Avoid_: Cycle, anniversary period

**Usage snapshot**:
A per-(Workspace, Usage period, metric) materialized aggregate of activity, finalized (made
immutable) at period close. Distinct from the raw Events it is computed from, which stay the
source of truth for audit and dispute. Besides the tokens a Workspace's inline intents used (a sum),
two metrics, aggregated differently: `emails_sent` is a
_sum_ of the email Outbound messages a provider outside accepted, whatever their surface or Sending
source (a Captured message and an Unconfirmed one are not counted), one per recipient, in a single total, each counted in the Usage period it was accepted in (a suppressed, held or failed
message is never accepted, so never counted); `contacts` is a **high-water-mark**
(the peak reached during the period) of identified Contacts — those with an email Destination,
erased Contacts excluded — never an instantaneous value, and never anonymous tracker Contacts. It
materializes live Events the same way a Broadcast recipient's rollup materializes engagement —
the Events are truth, the snapshot is the closed, reproducible figure.
_Avoid_: Meter, counter, quota (quota is an allowance, not a measurement)

**Service credential**:
A machine identity of the Staff surface, next to the human Staff member and not a User: a bearer value
that lets a service call the service endpoints without a login, held by no Workspace and no
Membership. It carries a name, a set of scopes (read usage, read Workspaces, read Users, write holds) and an
optional expiry, and records when it was last used. Created, rotated and revoked only by a
command an **Edition** adds (no endpoint can mint or change one); the value is shown once
and only a hash is stored. A service may hold two active credentials at once so a rotation has no
downtime. The service endpoints are served only by a separate internal listener, never on the public
port. Its writes are recorded in the Audit log under its name, which customers see only as
"sphericon staff".
_Avoid_: API key, API token (that is a Workspace's), service account, Staff member

**Service feed**:
The rows of one kind that changed, in the order of their changes, that a service reads page by page
through the service endpoints with a **Service credential** to keep its own copy in step: the
Workspaces with their Organization and their Owners, the Organizations with their Organization
Owners, the Users with their consent to mailings, and the hosts of the
Tracking domains, one **Tracking host change** per host a Tracking domain starts or stops serving. A
deleted User stays in the Users' feed as a **User tombstone**, so the service learns of the
removal.
_Avoid_: Sync

**Live usage**:
The same per-(Workspace, metric) figures for the Usage period still open: not final, with the
time it was last computed. Read from a worker or cache, never a recount on read, and counting
sends still in flight: every pending email Outbound message, a released claim included. It is what lets a reader notice a limit being approached before the period
closes; the Usage snapshot remains the only final figure.
_Avoid_: Current usage, real-time usage

**Local-time schedule**:
A Broadcast's schedule for a date and a time of day reached in each Recipient's time zone (the
Contact's, else the Workspace's), so each gets it at the same local hour. It runs from the moment the
time comes in the Earth's first zone (UTC+14) to the moment it comes in the last (UTC−12), and cannot
be armed once the time has come in the first. Not for a Split test or a Broadcast series.
_Avoid_: Timewarp, time zone sending, send-time optimization (choosing a moment per person, which the
app does not do)

**Sending window**:
The hours and days of the week, in the recipient's local time, in which a Workspace's marketing SMS
may go out (8:00 to 20:00 every day unless it changes it, with windows of its own for countries).
It must be open in every zone that may be the recipient's: the Contact's time zone, if any, and the
zones of the number's prefix. A message outside it is deferred; one for which no moment of the week
is open is Skipped; the Preference page sends no fresh link on SMS, so no message the person asked
for meets it, and Transactional is email-only.
_Avoid_: Quiet hours (the hours outside it), send window, DND

**Staff hold**:
A reversible state of a Workspace, or of an Organization, that **freezes all outbound sending** — all three send surfaces
(Broadcast, Automation, Transactional), exactly like Workspace suspension — set by a Staff member
through the Staff surface for a reason other than reputation. Several can coexist: each is
stored separately under its own key, with a reason shown to the Workspace Owner, an optional action URL (where an Owner or Admin can resolve it) and an expiry the
setter must renew (required, and no further ahead than 32 days), and each is cleared by its own setter (for a service's hold, any Service credential with `holds:write`) or by its expiry. It is a **distinct
cause on the same core chokepoint**, never a repurposing of suspension: the send path asks one
question ("may this Workspace send now?") answered by several independent freeze reasons.
Messages are **held, not failed**: they wait and go out when the hold lifts. Every change records
the Staff member that made it. A hold set on an **Organization** holds every Workspace in it, one
created later too, and stands apart from the Workspaces' own holds. Its link is shown only to those
with a role in the Organization; a Workspace's Owners and Admins are told which Organization Owners
to turn to. Every change of it is recorded in each live Workspace's Audit log.
_Avoid_: Suspension (that is the reputation freeze), ban, lockout

**Account link**:
The Billing page of an Organization: a link in the app, shown only to an Organization Owner or a Billing member and only
when the installation is configured with an address and a signing key, that opens an external account page carrying a
short-lived (about two minutes) signed token naming the user, the Organization and the role. The token is signed
asymmetrically and the app publishes its public key as a key set, so the receiver verifies it with
no shared secret. The app never calls the address and keeps nothing about the receiving side.
Unconfigured, the operation answers 404 and the link is absent.
_Avoid_: SSO (nothing is federated: the receiver keeps no session of the app), magic link

### Self-hosting lifecycle

**Instance**:
One installation of the app: one database and every Workspace in it, whatever the number of
processes serving it. The unit that is upgraded, backed up and counted in a Telemetry report. The
SaaS is an Instance too, but never reports on itself.
_Avoid_: Installation, deployment, tenant (that is a Workspace), server

**Mode**:
Which kind of deployment an Instance is: `selfhosted` (the default) or `saas`. It alone decides
what differs between them, such as whether the Instance reports to the project; no separate
setting does, except that a Staff member may turn Sign-up away from the Mode's default. It is not a License key and
unlocks no Enterprise feature.
_Avoid_: Edition (that is what a program adds to the core), plan, tier, flavour

**Edition**:
What a program adds to the core: the Enterprise features, as a module outside the core's repository. The
core's own program adds none, and the core names no Edition (ADR 0393, ADR 0400).
_Avoid_: Mode (that is `selfhosted` or `saas`), plan, tier, version

**Instance id**:
A random identifier an Instance generates for itself at first start. It is derived from nothing
(no Workspace, User, host or address) and identifies no one, only lets reports from the same
Instance be told apart over time.
_Avoid_: Install id, machine id, license id

**License key**:
The signed token that switches the Enterprise features of an **Edition** on, with an optional expiry; the core's
own program reads none. With
none, or after it has expired, the Instance runs the core alone and loses no data; a key that does
not verify is a mistake and stops the start.
_Avoid_: Licence, serial, activation code

**License feature**:
One of the Enterprise features a **License key** switches on, each on its own: audit, retention,
staff.
_Avoid_: Edition (for one feature), module, add-on

**Release check**:
The Instance asking where the newest published release is, so the owners of every Workspace and
the Staff member can be told one exists. It sends nothing about the Instance and is independent of
the Telemetry report.
_Avoid_: Update ping, phone-home

**Telemetry report**:
The anonymous, exactly documented summary an Instance sends to the project: coarse facts about the
Instance, never about a Workspace, Contact or person. On by default, switchable off by the
Self-hoster's configuration (which then wins) or by a Staff member in the Staff console. The first
one is sent only after a Staff member has acknowledged its notice there. Not the Self-hoster's own
OpenTelemetry metrics, which go to a collector the Self-hoster chooses.
_Avoid_: Usage ping, phone-home, analytics, tracking (that is the tracker on customer sites)

**Self-hoster**:
The person or team that runs an Instance on their own infrastructure. The app knows them as its
Staff member, once one is created; a Workspace's owner may or may not be the Self-hoster.
_Avoid_: Operator (the former name of a platform Staff member), system administrator, sysadmin,
admin (that is a Workspace Role)

**Upgrade**:
Moving an Instance to a newer release: the new version of the app and the database changes it
needs, applied before the new version serves anything. An Upgrade never stops an Instance that is
running.
_Avoid_: Update, migration (that is only the database part), deploy

**Upgrade note**:
What a Self-hoster must do for a release beyond the Upgrade itself, written after `Upgrade:` in the
`BREAKING CHANGE:` footer of the change (`none` when there is nothing to do) and read from that
release's CHANGELOG.md, which the binary carries; `sphericon upgrade-notes` and an **Upgrade** show
them.
_Avoid_: Release note (all of a release's changes), migration note

**Docs link**:
An address on the project's site that a release shows to a User or a Self-hoster (in the app, in
`sphericon doctor`, in an error, in the Helm chart's alerts). Once one release carries it, it
answers for good, with its page or a redirect. A third-party page is reached only through a Docs
link, never directly.
_Avoid_: Permalink, help URL, external link

**Major**:
A release that may remove what earlier releases added: a table, a column, a field of a queued job or
event. Every release between two Majors only adds. An Upgrade may skip any releases inside a Major
but passes through the last release of each Major it crosses; before 1.0 each `0.MINOR` is a Major.
_Avoid_: Breaking release

**Encryption key**:
The keyset an Instance seals its stored secrets with (provider credentials, signing secrets, DKIM
private keys, Second factor secrets, the sealed fields of HTTP steps and actions), set by the
Self-hoster. Rotating it adds a new primary key and keeps the older ones for reading; once a Secret
re-encryption has found every value current, the older keys can be retired.
_Avoid_: Master key, encryption secret

**Secret re-encryption**:
Storing every secret the database holds again under the primary key of the Encryption key, so that
the older keys can be retired. No secret changes its value, only the key it is sealed under; a value
saved while it runs is skipped, and a second run finds it current.
_Avoid_: Rekey, key migration

### On-site forms

**On-site form**:
A popup, slide-in, bar or embedded form that the first-party tracker shows on the customer's site.
It captures Contacts and their consent or displays a notice without asking for input. The frontend
calls one whose content has no answer control (a field, a checkbox or a submit button) a
**banner**; a popup is never one. It is a **Versioned definition**. Its live version holds the content, Display rules, audience, frequency,
Placement and schedule. The name, Format and status stay on the form. Display rules can select
known Contacts or use Segment membership. Everyone who sees a given version sees the same
content, without merge tags. An On-site form is outside the Channel model. Showing a form
creates no Outbound message (ADR 0085).

The browser can display a title, description, email and first-name fields and a permission
checkbox. The editor design also covers a graph of **Form steps**, Questions and Form results
(ADR 0313), a Teaser for popups and slide-ins, and per-device overrides (ADR 0094).
_Avoid_: On-site message, site message, campaign, widget, popup (as the umbrella term)

**Form submit**:
A visitor sending the displayed version of an On-site form. Archive ends acceptance immediately.
Replacement or deactivation allows an hour to finish. There is one `onsite_form.submitted` Event per filling, at the Form step that
names the person (or at the last step of a form that names no one); in a **Quiz** it carries the
answers, the path and the Form result the server picked. Unlike Identify it is typed by
anyone, so it binds only an anonymous Visitor to the Contact it names, never moves a Visitor that
belongs to another Contact, and only fills a known Contact's empty attributes. A ticked tracking
checkbox grants **Engagement tracking consent** for the email typed into it, with that email's
consent: at once while marketing email may go to an address that is not a **Verified address** or no
confirmation email is set up, on confirmation otherwise. It is not granted when a Suppression or the limit on confirmation emails stops that email.
A Form submit acts on nothing else: Tags, enrollments and calls are a Rule's, reacting to its Event.
There is no submission record besides that Event. It records no consent for a phone typed into it (that comes from a message the
person sends) and never lifts an `everything` Unsubscribe or a Suppression; returning through a
form takes the email confirmation link. An address at a domain that cannot receive mail is refused in
the form (ADR 0117), also one a Contact already holds, so the answer tells nobody whom the Workspace
has. A filling that fails a bot check (a honeypot, a minimum fill
time) is answered as any other, with success where its answers are accepted, and is no Form submit: it
records nothing but the form's spam count (ADR 0315).
_Avoid_: Submission, lead, conversion (that is a figure)

**Display rules**:
What decides when, where and to whom an On-site form shows: its triggers, any one of which shows it
(a delay, a scroll depth, exit intent on a desktop, an Event the tracker records on the page), or
instead only a click or a call from the site; and its conditions, which must all hold: its **Page
rules**, the visit (pages seen, new or returning Visitor, the UTM and referrer the visit began with),
its audience (everyone, anonymous Visitors, known ones, in or not in a Segment, whose Condition is
copied when the form is published) and its schedule (ADR 0089). The browser applies the triggers,
the Page rules and the visit; the server decides the audience.
_Avoid_: Targeting rules, conditions (a Condition is the Segment grammar), triggers (only one part)

**Page rules**:
Where on the customer's sites an On-site form or a Display may show: URLs, with their host, to
include and exclude, and the device. Checked when it would show, and again on each navigation while it
waits. They
say where, never whom: a Display's recipient is the sender's, and a Site message whose Page rules
never match stays in the Inbox (ADR 0328).
_Avoid_: Targeting, page targeting, audience, URL rules

**On-site priority**:
Which of several On-site forms and Displays that qualify at once takes the page: `high`, `normal`
or `low`; on a tie the newest send or publish. One overlay (a popup
or a slide-in) at most per page view, one bar, one occupant per Placement; what is on screen is
never replaced, and the loser waits for a later page view (ADRs 0092, 0328).
_Avoid_: Form priority, weight, rank, order

**Teaser**:
A small tab of a popup or slide-in On-site form that opens it on a click: shown before the form,
after it is closed, or both. On a phone a popup opens from its teaser by default.
_Avoid_: Launcher, tab, minimized form

**Format** (of an On-site form or a Display):
How an On-site form or a Display sits on the page: `popup` (a modal over the page), `slide-in` (a
box in a corner), `bar` (a strip at the top or the bottom) or `embedded` (inside the page, in a
Placement). A form's is chosen when the form is created and never changed; a form in another
Format is made by **Duplicate**. A Display's is part of its Message content (ADR 0328).
_Avoid_: Type, layout, kind

**Form step**:
One screen of an On-site form. A form is a graph of them: a Form step with a Question leads to the
next by the first condition on the answers that matches, or to its default step. One Form step names
the person, on every path to a Form result; the step after a plain form's submit is its success step
(ADR 0313).
_Avoid_: Step (an Automation's), page, screen

**Question**:
A Form block offering one or several choices fixed at authoring, whose answer leads to the next Form
step and the Form result. Its answer stays in the Form submit's Event and, when it is mapped, fills an
empty Custom field.
_Avoid_: Field (typed, not chosen), poll, survey item

**Form result**:
The last Form step of a Quiz, which the server picks from the answers against the version the visitor
saw: the first condition that matches, else the default. It acts on nothing; a Rule acts on it
(ADR 0313).
_Avoid_: Outcome (an Outbound send's), ending

**Quiz**:
An On-site form whose Form steps branch on Questions to a Form result. Not a Format or a kind of
form: any Format can hold one.
_Avoid_: Survey, funnel

**Hidden field**:
A Form block the visitor never sees, filled from a URL parameter, a cookie or a value the site's code
sets, and kept in the Form submit's Event; mapped, it fills an empty Custom field.
_Avoid_: Hidden input, tracking parameter

**Form block**:
One piece of content in the On-site form editor design (ADR 0094). Blocks include headings,
text, images, email fields, Questions, Hidden fields, buttons and two columns of blocks. The design lets an author see
what the site will show and change or hide a block on a phone. The "check your inbox" block of the success
step shows only while marketing email goes only to a **Verified address** (ADR 0428). One opt-in block is planned:
a prefilled START link for SMS, with a QR code on desktop (ADR 0088).
_Avoid_: Element, widget, component

**Form host**:
The Instance hostname from which a customer site loads the browser SDK and On-site forms.
It also accepts Form submits, so visitors can respond even when the Tracking domain is blocked.
_Avoid_: CDN, widget host, forms domain

**Placement**:
The name the customer's site gives an element it reserves for an embedded On-site form or
Display, which names the Placement it fills; the On-site priority picks one occupant. A name only,
not a record: changing what fills it never changes the site.
_Avoid_: Slot, container, zone, anchor

**Duplicate** (an On-site form):
Making a new, inactive On-site form from the live version or the draft of another, possibly in
another Format; what the new Format cannot hold (a teaser, for an embedded form) is left out.
_Avoid_: Clone, copy

## Channels & future surfaces

**Contact**, **Visitor** and **Event** are shared across Channels. A Sender sends on one
Channel. Send-eligibility depends on the Channel and Destination. Each Channel has its own
Message content.

An **On-site form** shows shared content on the customer's site. The Form host serves the
browser SDK and accepts Form submits. A visitor can respond to a public form even when tracking
is blocked. Checking Segment membership requires Tracker consent (ADR 0296).

A **Site message** is designed, not built (ADR 0320): a Broadcast or an Automation sends it to a
known Contact on the customer's site, as a Display, an Inbox item or both, and the Contact
returns to it in the **Inbox**. Workspace members use the **Test inbox** to inspect Captured
messages before sending anything to a real recipient (ADR 0058).

An **On-site chatbot** would share the same identity model. Two-way conversations remain
outside the sending, eligibility and sequence model.

## Anti-vocabulary (rejected concepts)

- **List / mailing list** — the old-school primitive that fused container + targeting +
  consent into one. Deliberately not used: pool = Contacts, targeting = Segment, consent =
  per-(Contact, Sending source) Unsubscribe. If a feature wants "the people on list X", model
  it as a Segment.
- **Tracking profile** — there is no separate person record for the behavioral/CDP side; the
  Contact _is_ the identity. (The old tracking profile is absorbed into Contact.)
- **Trait** — the schemaless CDP attribute. Not a separate concept: every non-core attribute
  is a typed, named Custom field (auto-created on first sight). We keep one governed attribute
  notion, not raw-traits-plus-promoted-fields.
- **Prospect** — a dropped, never-read flag. "Not yet a real contact" is not a stored term;
  it is the anonymous/un-identified state of a Contact, and mailability is derived anyway.
- **Contact status / subscribed flag** — send-eligibility is not a property of a Contact;
  see Send-eligibility above.
- **Blacklist** — internally the concept is Suppression. "Blacklist" in email means
  external DNSBLs (sender IP/domain reputation), a different concern not modeled here.

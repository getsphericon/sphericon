---
build: [1500, 1604]
---

# Double opt-in: confirmation as a positive event, not a subscription status

EU regulation requires, for many acquisition flows, a _confirmed_ opt-in: the contact must actively confirm
before marketing may flow, and the sender must be able to **demonstrate** that consent (GDPR Art. 7). This is
table-stakes for anyone sending to the EU, self-hosters included, so it is **core**.

The hard part is polarity. The consent model ([[0001-send-eligibility-model]]) is deliberately **subtractive**:
mailability is _derived_ from the **absence** of a (channel, destination)-keyed opt-out. There is no positive
"subscribed" record, and a contact status flag was explicitly rejected. Double opt-in needs a **positive** fact.
This ADR adds it **without** a status flag, by extending ADR 0001 and not reversing it: the source of truth is
an immutable Event plus a derived destination-keyed row, and the Contact still stores no subscription status.

## Decisions

### Scope: one-time acquisition confirmation, not a consent state machine

Confirmation is a **one-time** fact obtained shortly after acquisition; once an address is confirmed it is just
a normal address under the subtractive model, and stays confirmed until it unsubscribes. There are no consent
versions, no periodic re-confirmation, no consent TTL and no granular per-topic consent.

### The model: a positive Event + a derived gate row, mirroring Unsubscribe

The survival asymmetry that unlocks the design: ADR 0001 keys opt-outs by destination because _losing an opt-out
on delete+re-import re-mails a refuser, a violation_. Run the same test on a confirmation: losing it forces
**re-confirmation before mailing**, which is friction and not a violation. It **fails safe**. So the reason that
forces destination-keying on the negative fact does not bind the positive one.

`Unsubscribe` already has the exact shape we need: a destination-keyed row (the fast eligibility read-model) _and_ an
`email.unsubscribed` Event (the immutable log and bus signal), in one transaction. Confirmation is its positive mirror:

- a positive, (channel, destination)-keyed **Confirmation row**, the fast eligibility gate;
- written in the same transaction as an immutable **`email.confirmed` Event** carrying _when / how / provenance
  / IP_: the source of truth, the GDPR Art. 7 proof, and a bus signal (a confirmation can trigger a welcome
  Automation). SMS and WhatsApp have Events of their own ([[0077-consent-on-the-new-channels]]).

Every Confirmation has its Event, whatever its provenance. The truth is an **immutable Event**, never a mutable
status column; the row is a derived read-model.

### Consent and a Verified address are two facts

That an address belongs to the person and that the person agreed to marketing are two facts, and neither implies
the other ([[0428-marketing-email-goes-only-to-a-verified-address]], whose tickets build this part):

- **Marketing email goes only to a Verified address**, by one switch of the Workspace that is **on by default**.
  Only an Owner or Admin changes it, in the console; `/api` and MCP read it. Turning it on marks nobody as
  verified.
- **A Confirmation is required on email only of a Contact a Data source or an Event brought**
  ([[0339-a-business-event-is-about-one-person-and-creates-a-contact-as-a-claim]],
  [[0396-an-event-names-its-person-by-any-alias-key-and-claims-someone-new]]), beside the Verified address and
  whatever the switch says. On SMS and WhatsApp it always is ([[0077-consent-on-the-new-channels]]).
- **The confirmation email gives both**: pressing Confirm records the consent and verifies the address.
- **On a `saas` Instance a person states once that the list consented** before marketing email is armed
  ([[0268-marketing-email-on-a-saas-instance-is-armed-after-a-person-states-the-list-consented]]).

### Import & provenance

An import never sends a confirmation email. A Contact imported or upserted through the API has a Confirmation
only when its row carries consent evidence, recorded with the provenance `imported` and the time the evidence
states, else now ([[0138-contacts-come-in-by-a-mapped-csv-import-and-leave-by-a-streamed-csv-export]]). Every
Confirmation (row and Event) carries a **provenance**, strongest first:

- `double_opt_in`: the person clicked, in the confirmation email or returning from `everything` on the
  Preference page on fresh proof of the address;
- `keyword`: a START on SMS or WhatsApp;
- `imported`: asserted by the customer, with its evidence;
- `carried`: it followed the Contact's email to a new address, and its Event is history that starts nothing
  ([[0274-an-email-confirmation-follows-the-person-to-a-new-address-and-a-phones-does-not]]).

The strongest provenance stands: a real `double_opt_in` is never downgraded by a later `imported`.

### What sends the confirmation email: a Confirmation request

A **Confirmation request** asks for one confirmation email to a Contact's email address. Nothing sends one
implicitly: creating or upserting a Contact through `/api`, the console, the batch upsert or an Identify sends
nothing, whatever the switch. Those doors also serve migrations and CRM syncs, where an implicit mail would be a
re-permission campaign to a whole list, and an Identify comes through the public collect key (ADR 0171).

A request is made by one of two parties, and the party decides what `everything` does:

- **The Workspace asks**: a Member from the Contact's page in the console, or `/api` and MCP, a send-class
  operation under a scope of its own. An `everything` opt-out or a Suppression of the address refuses it (409,
  naming which): soliciting re-permission from someone who left everything is itself a violation, and ADR 0121
  puts Members, the API and MCP in one class that never undoes the person's refusal.
- **The person asks**: an On-site form submit (ADR 0088), the "send a new link" of an expired confirmation link,
  and the Preference page's return from `everything` from an older link (ADR 0121). Only Suppression stops it:
  returning after leaving everything goes through this email.

A request for a Verified address that already holds a Confirmation sends nothing and answers that it is
confirmed. A request is for the address the Contact holds when it is asked: an address changed before the email
goes out sends nothing. A request is accepted (202) and sent by a job through Outbound send; a per-source Hold
(ADR 0015) delays it as it delays a Broadcast, it never falls back to the System sender.

### The subscription-bombing limit

Confirmation emails are a **subscription-bombing** vector: a form submits a victim's address repeatedly, from
anywhere. A Destination receives **at most 3 confirmation emails per Workspace in 24 hours**, whoever asks, the
Preference page's `preference` messages included (ADR 0121). The number is fixed, not configurable, as the Test
send caps of ADR 0041 are. The requests anyone can make for an address also share a limit across the Instance's
Workspaces, so many Workspaces cannot be used to bomb one person
([[0315-a-form-submit-that-fails-a-bot-check-is-answered-with-success-and-recorded-as-spam]]). Over a limit the
Workspace's request gets 429; the person's request gets the same answer as an accepted one, so a form says
nothing about an address. The On-site form keeps its own proof-of-work and collect limits (ADR 0088).

### The confirmation email

- **It is an Outbound send of its own kind, `confirmation`** (ADR 0015), the word ADR 0130 already gives its
  `Feedback-ID`. It has no Sending source, no unsubscribe footer or `List-Unsubscribe` (ADR 0012), no open pixel
  and no rewritten links, and it is outside the frequency cap and the sending window (ADR 0137, ADR 0134). Like
  any Outbound send it passes the freeze check, the Sending-domain gate and DKIM signing.
- **Its eligibility is a named mode of Send-eligibility**, chosen by who asked: Suppression and `everything`
  when the Workspace asked, Suppression only when the person did. Send-eligibility takes its mode as a closed
  type, so a new kind of message that names no mode does not compile.
- **The Workspace sets it up once**: the From (an address on a verified Sending domain and a name), the subject,
  an introductory paragraph, the button's label and the closing line. The defaults are in English on every
  Instance and name the Workspace
  ([[0381-a-recipient-reads-the-browsers-language-and-the-interface-is-in-the-instances]]). The rest is fixed by
  sphericon: the Confirm button carrying the link, and the Workspace's postal address when it has one (ADR 0156
  does not require it: this is not marketing). The link cannot be edited out because the author never writes it.
  The email and the confirmation page are in the Workspace's Brand kit, read live, as the Preference page is,
  and the page is in the browser's language.
- **A request is refused** (409 `confirmation_email_required`) while the Workspace has no confirmation email set up.

### The link: `GET` shows, `POST` confirms

The confirmation link carries a sealed token ([[0279-the-token-of-a-mailed-link-is-sealed]]) that names the
Workspace, the Destination and the Contact and, unlike an unsubscribe link, **expires** after 7 days. The link
is method-split: **its `GET` leads to the page and records nothing; the `POST` of the page's "Confirm" button
performs** the confirmation, the row and the `email.confirmed` Event in one transaction.

Scanner-safety is **load-bearing for legal validity here, not just UX**, and higher-stakes than ADR 0012: a
scanner GET that falsely _unsubscribes_ is annoying; a scanner GET that falsely _confirms_ **fabricates consent
you never had**, poisoning the exact audit trail double opt-in exists to create. The explicit button-click _is_
the deliberate human act that makes the opt-in valid.

**The confirmation lifts an `everything` opt-out**: pressing Confirm on a link delivered to the address no more
than 7 days before is the person's own act on fresh proof, as a widening on the Preference page is (ADR 0121).
It deletes that Unsubscribe and records `email.resubscribed`, then the Confirmation, ordered with the opt-out by
when each occurred (ADR 0154). A per-source opt-out is not lifted: the person returns to everything else and
keeps the narrower refusal.

**Only a delivered link proves the address.** What a link of a Captured message records counts for captured
sends alone: a send that delivers outside sees no Confirmation and the opt-out still standing, and the real
request can still be asked for ([[0058-a-test-inbox-is-a-provider-the-send-path-does-not-know]]).

### Eligibility ordering: negatives dominate

The positive gates are the **lowest-priority layers**, after the negative ones (Suppression, `everything`,
source, the Control group), so confirmed-but-suppressed and confirmed-but-unsubscribed both correctly don't
send. An **`everything` unsubscribe invalidates the Confirmation row** (deletes the gate row; the immutable
Event preserves "confirmed at T1, left at T2"), so stale consent never silently reactivates. A _per-source_
unsubscribe does not invalidate confirmation (narrower than leaving entirely).

### Expiry & purge

- The page of an expired link offers to send a new one, a request the person makes: the expired token, still
  verifiable, names the Destination and the Contact.
- Never-confirmed requests are **purgeable** (data minimization: no consent, don't retain PII forever). This is
  a **principle**; the mechanism belongs to erasure and retention, not to a second retention engine here.

## Considered options

- **Pure event-derived eligibility** (no row, a lookup in the events table). The events table is huge, and
  finding a destination in it needs a new index and normalization discipline, where the small positive row is a
  cheap predicate and writing both a row and an Event is what Unsubscribe already does.
- **A Contact status flag.** The ADR 0001 hazard: lost on delete+re-import, conflates choice with deliverability facts.
- **A require-confirmed-opt-in policy of the Workspace, off by default.** We did this and dropped it for the
  switch of ADR 0428. Off, a Contact could be mailed at an address that may be mistyped or somebody else's; on,
  a site had to record a consent to say that an address works. Turning it on also recorded a `grandfathered`
  Confirmation for every mailable address, and no address becomes verified by a switch.
- **Sending on every Contact create.** It mails whole lists from a migration or a CRM sync, and lets anyone with
  the collect key make the Instance mail an address. Notifuse, an open-core peer, also lets imports and API
  writes skip double opt-in.
- **Letting the API's request pass `everything`, as a customer's own sign-up form stands behind it.** The API
  cannot show that a person asked, and a Member would reach through a token what the console refuses. The person
  comes back through an On-site form or the Preference page.
- **A Template for the confirmation email.** A Template edited later could lose the link, and the check would be
  a rule at runtime. A fixed frame around the Workspace's words keeps the link by construction.
- **The System sender for a Workspace that cannot send.** It would make the platform's domain mail any address
  typed into a form.
- **Lifting `everything` only with a link issued after the opt-out.** The Preference page already lets a link of
  the last 7 days widen whenever it was sent; a second rule for the same proof would differ by door.
- **The Transactional kind for the confirmation email.** Its counts and reports would mix the customer's mail
  with sphericon's.

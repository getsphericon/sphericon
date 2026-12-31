---
build: [4439]
terms: [Feedback-ID]
---

# Deliverability is observed through Feedback-IDs and content checks

A Workspace sees its deliverability through its own figures: the Complaint rate and the Bounce rate per
Sending domain (ADR 0011), computed from the Delivery notices its Integrations' Ingest hooks bring back. The
Complaint rate leaves Gmail out, since Gmail reports no complaint per message (ADR 0185). Three views it lacks
are common in the field:

- **Gmail's own view.** Gmail sends no per-message complaint to senders. It reports aggregates in
  Postmaster Tools: a domain's spam rate, its compliance with Gmail's sender requirements and, by
  the `Feedback-ID` header, a spam rate per identifier the sender chose. Postmaster Tools v2 has no
  domain or IP reputation, and Google has announced the retirement of the v1 dashboards that show it.
- **The feedback loops of Yahoo and Microsoft**, which send each complaint as an ARF report by
  mail.
- **A check of a message before it is sent.**

Gmail's header is `Feedback-ID: a:b:c:SenderId`: up to three identifiers and the sender's id,
counted per identifier and only above a volume. It must be signed by DKIM. Amazon SES writes the
header itself: the sender sets `a` and `b` through the tags `ses:feedback-id-a` and
`ses:feedback-id-b`, and SES fixes `c` and the SenderId. sphericon builds and signs every email
itself and hands SES the raw bytes (ADR 0010), so a header SES adds is not under the Workspace's
DKIM signature.

## Decision

### Scope

- **This decision covers the `Feedback-ID` header and content checks.** The ARF feedback loops arrive by
  mail, which the app does not receive; complaints that a provider forwards (SES does) already reach
  Suppression. Gmail's figures are read by the customer in Postmaster Tools. Seed tests of inbox placement and
  Microsoft SNDS are left out: SNDS reports by IP, and a provider's IPs are shared.

### Feedback-ID

- **Every email a Workspace sends carries a `Feedback-ID`.** Its field `a` names the send's
  origin: an opaque id of the Broadcast or the Automation, or one of the fixed words
  `transactional`, `confirmation` (an opt-in confirmation mail), `preference` (a fresh link of the
  Preference page, ADR 0121) and `test` (a Test send). Its field `b` is an opaque id of the
  Workspace. A header every recipient can read carries no database id and no name. Each field has
  its own prefix, so no value repeats across fields, as Gmail asks. A Notice, sent by the Instance
  through the System sender, carries `notice` and no Workspace. It is not the Sending source of
  ADR 0012: a Broadcast's Sending source is `broadcasts`, and Gmail is asked for each Broadcast.
- **The Send route decides who writes it**, by its provider adapter. Through a provider that builds
  the header from inputs (SES's tags), sphericon passes `a` and `b` as those inputs, and the header is
  under the provider's DKIM signature, not the Workspace's. Through SMTP or a provider that leaves
  headers to the sender, sphericon writes the header itself, with a SenderId set by the Instance, and
  signs it in the DKIM `h=` list beside the `List-Unsubscribe` headers (ADR 0012). Through a provider
  that writes its own header with no input, sphericon writes none: two headers are malformed.
- **What reaches Gmail is proven per provider before it is relied on**: an acceptance send through
  the real provider shows one `Feedback-ID`, the fields sphericon meant, and which signature covers
  it. A message that cannot carry the header is still sent: it is an observation aid, unlike the
  unsubscribe headers whose absence fails a send (ADR 0012).

### Content checks

- **An email is checked against fixed rules, never scored.** The rules that read the message are in
  [[0188-content-checks-flag-placeholders-hidden-text-and-no-reply-senders]]. Two more: a merge tag that
  renders empty or fails for the preview Contact, and the list of the hosts the message links to, with the
  new ones marked ([[0132-what-an-injected-agent-could-do-is-bounded-by-origin-marks-an-egress-lock-and-review]]).
- **They are warnings, never holds.** They run on each Variant of a Broadcast. They show in the editor, and at Schedule of a Broadcast and
  Publish of an Automation; a Template, which a Transactional send uses, shows them in its editor and
  when it is saved. A merge tag is checked with the sample merge data a Test send uses. They are not
  the checks that hold a Broadcast, which stay as they are; ADR 0012's missing-DMARC warning stands
  beside them in the same list. A spam score (SpamAssassin, a seed network's score) is not built in: it
  is a black box and a heavy dependency, against the stance of honest ratios over black-box scores.

## Consequences

- Outbound send writes or passes the `Feedback-ID` by route; the Instance gains a SenderId setting.
- The email editor, Schedule and Publish gain the content checks.

## Considered options

- **Connecting Postmaster Tools and showing its figures.** It asks a Google OAuth client of whoever runs an
  Instance, for figures that come a day late, for a whole domain and only above a volume. The customer reads them at
  Google, broken down by the `Feedback-ID`.
- **A Feedback-ID only on marketing mail.** Transactional mail shares the domain's reputation, and a
  complaint about it is worth seeing apart.
- **A built-in spam score.** See above; the rules say what to fix, a score does not.
- **SNDS and seed tests.** SNDS reports shared IPs; seed tests need a network of mailboxes.

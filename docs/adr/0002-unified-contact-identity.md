# One Contact identity: absorb the tracking profile, attach events by stable id

There is a single person record per workspace — the **Contact** — covering both the behavioral/CDP identity and
the marketing audience member. A Contact is anchored by a stable internal id, with `subject_id` (the customer's
own user id), `email`, and `phone` as alias keys (each unique per workspace, any of which may be absent). It
owns its Visitors (anonymous devices), and is the thing Events attach to and the thing campaigns are sent to.

**Events attach to a Contact by stable identity resolved at ingest, never by email.** This is
the core fix. The previous model joined Contact↔Event on the email string, which (1) made all
pre-Identify anonymous activity invisible to segmentation, and (2) discarded the multi-visitor
/ email+phone alias resolution the tracking side had already done. Identity-keyed attachment
plus stitching anonymous Events onto a Contact at Identify time makes the full behavioral
history available to segments.

**A Visitor never becomes a Contact on its own.** A Contact is made only when something brings an alias key: an
Identify ([[0072-identify-writes-a-contacts-core-attributes]]), a form submit
([[0086-a-form-submit-binds-only-an-anonymous-visitor-and-only-fills-a-known-contact]]), the API, an import, or
a live Event that names someone the Workspace does not know. A Contact made by an Event is a claim without
consent ([[0396-an-event-names-its-person-by-any-alias-key-and-claims-someone-new]]); a Backfill makes none.

**What a public door says is a claim.** An Identify without an Identity token binds only an anonymous Visitor or
one already its Contact's; only a proven Identify moves a Visitor that belongs to another Contact
([[0171-an-identify-through-the-collect-key-is-a-claim-until-the-customers-server-proves-it]]).

**Two Contacts of one person are joined only by a deliberate Merge**
([[0128-two-contacts-of-one-person-are-merged-by-a-deliberate-act]]). An Upsert whose keys resolve to two
Contacts does not fail: it writes to the first by `subject_id`, `email`, `phone`, leaves the key another holds
unfilled and records a Duplicate candidate.

Mailability is derived, not a stored status ([[0001-send-eligibility-model]]), so a Contact with no address is
harmless in the audience table: it simply never passes send-eligibility.

A Contact need not keep any alias key, so an update may clear the last remaining one with an explicit null (JSON
Merge Patch); such a Contact simply becomes anonymous-like. The API does not enforce "at least one alias key".

## Considered options

- **Keep two tables (TrackingProfile as CDP staging + Contact), just join events by
  `subject_id`.** Rejected: preserves duplicate identity and a Profile↔Contact sync problem,
  and "join by subject_id" breaks import-only Contacts, which have no subject_id at all. The
  real work is one identity _resolved across every source_ (import, API, form, tracker), not
  a join-column swap.

## Consequences

- `Contact.email` is optional; identity is multi-key (subject_id / email / phone).
- Segment event-conditions compile against the identity link, not `event.email`.
- Events remain immutable and append-only, with denormalized identity snapshot fields kept
  for debugging only — the authoritative link is the stable id.

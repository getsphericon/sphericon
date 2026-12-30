# Send-eligibility: (channel, destination)-keyed Suppression + scoped Unsubscribe, no contact status

A Contact has no "subscribed/unsubscribed" status. Whether a message on channel C from sending source S may
reach destination D (the channel-specific address: email, phone, messenger id) is decided in layers:

1. (C, D) in the **Suppression** list → never.
2. (C, D) **Unsubscribed** from _everything_ → never.
3. (C, D) **Unsubscribed** from any source that covers the message → never: S itself, all Broadcasts for an
   issue of a Broadcast series ([[0135-a-broadcast-series-makes-an-ordinary-broadcast-at-each-occurrence]]), and
   the Topic S belongs to ([[0276-a-topic-is-an-optional-sending-source-over-several-senders]]).
4. The Contact is in the Workspace's **Control group** → never
   ([[0163-a-workspaces-control-group-receives-no-marketing]]).
5. The positive facts the Channel asks for are missing → never: a **Confirmation**
   ([[0013-double-opt-in-confirmation]], [[0077-consent-on-the-new-channels]]) and, on email, a **Verified address**
   ([[0428-marketing-email-goes-only-to-a-verified-address]]).
6. Otherwise send.

Transactional messages skip layers 2 to 5 but still respect Suppression. Consent is per-channel: an email
opt-out never silences SMS. Targeting is always a Segment; every layer only _subtracts_ from a send.

A sending source is automatic: it _is_ the sender. Each Automation is its own unsubscribe scope, all Broadcasts
share one ("broadcasts"), inside which each series has a narrower one, plus a reserved "everything" scope. A
Topic is the one source a Workspace may author, over several senders, and it is optional. The default in-email
unsubscribe link is scoped to the source; "from everything" is a separate, deliberate action, so a per-source
unsubscribe never silently loses the whole contact.

Both Suppression and Unsubscribe are **keyed by (channel, destination) per workspace, not by
contact id**, with a nullable `contact_id` kept only for display. This is the deliberate,
surprising part: it is what lets an opt-out survive contact deletion + re-import, which we
require for GDPR erasure — the opt-out is the minimum data retained to honor the refusal.
A contact flag would silently re-enable mailing to someone who unsubscribed the moment they
are deleted and re-imported.

Suppression is global and a compliance ratchet (a hard bounce, a complaint or a Soft bounce run, ADR 0186, does
not auto-clear); Unsubscribe is per-(channel, destination, sending source), and the person can take it back
([[0121-a-preference-page-per-destination-and-only-the-person-lifts-a-refusal]]). The two stay separate concepts
(not one table) despite both being destination-keyed opt-outs.

The key is `(channel, destination)` rather than a bare email because re-keying the one compliance-critical store
after the fact is expensive. The destination carries its channel, so the same registry serves every channel
without reshape.

**One rule, evaluated per message at send time.** The layers are implemented **once**, as a rule keyed by
(channel, destination) and not by Contact, because a Transactional destination may have no Contact. Audience
selection for a Broadcast uses a batch form of that same rule, and the authoritative check is repeated for every
message at send time and fails closed, so an unsubscribe or Suppression that lands after planning still takes
effect. Address normalization happens in one place. See [[0015-outbound-send-single-chokepoint]].

## Considered options

- **A flag on the Contact (`status`/`unsubscribed`).** Rejected: lost on delete+re-import
  (compliance hazard), and conflates a contact's marketing choice with provider deliverability
  facts (bounce/complaint) that may arrive for addresses with no contact at all.
- **Hand-authored Topics as the required consent unit.** Rejected: nobody wants to author consent
  categories before sending; the natural, automatic scope is the sender itself.
- **Mailing Lists.** Rejected entirely: Lists fuse container + targeting + consent. We keep
  them split — pool = Contacts, targeting = Segment, consent = per-source Unsubscribe.

## Consequences

- The "is this contact unsubscribed?" shown in the UI is **derived** (a lookup against
  unsubscribe/suppression by the contact's destinations), never a stored contact field.
- Segment rules filtering on deliverability compile to a NOT-EXISTS against the
  suppression/unsubscribe tables (same shape as the existing event-correlation rules),
  rather than a column predicate on `contacts.status`.

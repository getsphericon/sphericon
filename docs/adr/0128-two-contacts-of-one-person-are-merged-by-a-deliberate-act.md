---
build: [4445, 4535]
terms: [Merge]
---

# Two Contacts of one person are merged by a deliberate act

A form may know someone by email while the customer's app knows them by subject id. A write
naming both cannot prove that both histories belong to one person. The team can decide that
after checking the records. Joining them is irreversible.

## Decision

Only a Member with `contacts:merge` (Owners and Admins) may merge Contacts in the console. There is no API token
scope. On a Contact's page the Member picks a second Contact in the same Workspace, chooses the survivor and picks
which conflicting keys to keep. Two Contacts that each stand for a User of the Instance are refused (ADR 0231). A
preview names what moves, the keys dropped, the refusals copied and the Enrollments that end. Confirmation repeats the
preview under both Contact locks in ascending id order and refuses an outdated choice. All writes commit together.

- **Keys and attributes.** The survivor fills missing keys, core attributes and Custom fields
  from the other Contact and keeps its own values otherwise. Tags are joined. Verification
  goes with its email. Dropped keys resolve nothing and may create a new Contact.
- **Consent.** Every consent row stays with its Destination. References move before deletion,
  including Confirmations. Each Unsubscribe and each Engagement tracking refusal on a dropped
  Destination follows to the kept one on that Channel with provenance `merge`. Confirmations,
  tracking grants and Suppressions do not follow. Both addresses already had consent histories
  of their own, unlike a change of address (ADR 0274). Existing tracking consent at a dropped
  Destination links to the survivor for Erasure only. A new Contact can claim the Destination
  and its consent independently.
- **History.** The survivor takes the other Contact's Events, Visitors, Orders and credits,
  Results, messages, Bindings, Start tokens, Rule Firings, skipped entries, Notices, deliveries
  and Live Events. When one Broadcast reached both, the second Recipient keeps its Destination
  and loses its Contact link. Both deliveries still count and appear in the survivor's export
  through their messages. An unsent duplicate with no message closes as on Erasure (ADR 0021).
  The survivor's first and last source are found again from the Events of both
  ([[0425-the-tracker-records-the-start-of-a-visit-and-a-contact-keeps-its-first-and-last-source]]).
- **Enrollments.** When both have active Enrollments in the same Automation with the same
  Enrollment key value (or neither has a key), the other's ends as `exited` for reason `merged`.
  All Enrollments move. A duplicate date occurrence loses its entry key and keeps the history.
  Ordinals continue after the survivor's. Future Steps use the survivor's Destinations, and
  entry policies read both histories.
- **Recording.** The other Contact is deleted. The Audit log records the removal. One System
  event on the survivor, `contact.merged`, names the removed Contact id, the User id and dropped
  key names, never their values. Webhook endpoints receive it. No other Event is recorded, no
  Rule fires and nobody is enrolled.

## Consequences

An Erasure or Data export of the survivor covers the combined records. A new reference to a
Contact needs a decision about how it moves. A conflicting Upsert warns its caller (ADR 0265).

## Considered options

- **Duplicate candidates.** A conflict can be a typo or an untrusted claim. Keeping pairs,
  their origin and dismissals would build a queue of guesses the team would have to review.
- **Former keys.** Remembering a dropped address would keep personal data solely to suggest
  another merge and could associate a reassigned address with the wrong person.
- **Automatic, bulk or programmatic merges.** A browser claim or a mistaken integration could
  combine unrelated histories without a person reviewing each pair.
- **Unmerge.** Subsequent activity cannot reliably be split between the original records.
- **Publishing field or Tag changes.** Reclassifying old history would start new campaigns.
- **Deleting consent at a dropped Destination.** A refusal must survive reuse of that address.

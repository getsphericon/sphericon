---
status: accepted
build: [3279, 3280, 3281, 3282, 3283, 3284, 3285]
terms: [Segment version]
---

# A Segment keeps a version of its Condition for each edit, and every use pins one

> **Amended by [[0346-an-automation-does-not-start-on-segment-entry]]:** the Segment entry Trigger is removed.

> **Amended by [[0326-form-figures-identify-receipts-and-an-archived-segment-at-publish]]:** a
> Confirmation counts on its form's day, a time zone change is not re-counted, an Identify receipt
> is kept 30 days, and an Automation's Publish refuses an archived Segment it would pin anew.

Amends [[0065-a-live-automation-or-rule-changes-only-by-publish]],
[[0089-display-rules-the-browser-decides-when-the-server-decides-whom]],
[[0135-a-broadcast-series-makes-an-ordinary-broadcast-at-each-occurrence]],
[[0202-a-broadcasts-audience-is-a-segment-chosen-in-its-editor]],
[[0283-the-contacts-of-a-segment-are-erased-by-hand]] and
[[0303-an-automation-can-start-when-a-contact-enters-a-segment]].

ADR 0065 closed a hole: editing a Segment changed who a scheduled Broadcast reached, with only a
write scope. It did so by copying the Segment's Condition into each use when the use is armed: a
Broadcast at Schedule, a Segment entry Trigger and an On-site form at Publish, the erasure of a
Segment's Contacts at its start, and, once built, a Broadcast series at Publish. Each copy
can drift from its Segment, so a Segment entry Trigger needs a refresh action and a "differs from
source" mark, and it recorded the Segment's Revision to tell, a number a rename moves too. A sent
Broadcast's report names the live Segment, whose Condition may no longer be the one that sent.

The rule this ADR sets: **a Condition a use has pinned never changes; a name is a label.**

## Decisions

- **A Segment keeps versions.** Every save that changes a Segment's Condition appends the next
  **Segment version**, numbered 1, 2, 3 per Segment and immutable. A rename or an archive makes
  none, nor does a save that changes nothing. A Segment is not a Versioned definition: it has no
  draft and no Publish, since an edit can no longer reach an armed send.
- **Revision guards edits only.** A Segment's Revision stays the counter an edit names (ADR 0119),
  and the version number is a separate one. A Revision never marks content a reader pinned; pinned
  content is a version. This holds for every resource.
- **A use pins a version when it is armed.** A Broadcast pins the latest version at Schedule (Send
  now included) and drops the pin at Unschedule. A Broadcast series, a Segment entry Trigger and an
  On-site form pin it at Publish, in their live version; each issue of a series inherits its
  series' pin. The erasure of a Segment's Contacts pins the version at its start, and its Audit log
  entry names that version instead of copying the Condition. A draft follows the latest version: its preview and its count read it.
- **No copy remains.** A use holds the Segment id and the version number, null while it follows the
  latest. A copied Condition, the Segment entry Trigger's recorded name and Revision, and its refresh
  action are removed. The Condition of a version is read through its Segment.
- **The audience is still resolved at send.** Recipients come from the pinned version when the send
  runs, so a Contact who matches after Schedule still receives it (ADR 0065).
- **A name is the Segment's own, read live.** A rename clarifies; it does not change what a use
  sent to. Reports, lists and Triggers show the Segment's current name and its archived mark, and
  no use keeps a copy of the name.
- **A newer version is a mark, adopted by a send-class act.** A report or an editor of a use shows
  its pinned version's Condition and, when the Segment has a newer version, that it changed since.
  Schedule again adopts it for a Broadcast; a series, a Trigger or a form adopts it through its
  draft, which follows the latest, and Publish.
- **A Segment shows where it is used and its history.** Its page lists the armed uses with the
  version each pinned, and the saved versions with their time, author and Condition. A save that
  makes a new version while armed uses exist says which stay on the previous one; it is not refused.
  A version diff and restoring a version are left for later.
- **Archive does not reach armed uses.** An archived Segment cannot be chosen anew, and the uses that
  pinned one of its versions go on sending from it.
- **Versions are kept.** None is deleted or collapsed (ADRs 0049, 0215). A value inside a version's
  Condition falls under the same erasure rules as a Segment's Condition does today.
- **A Score leaf cannot be pinned.** A Score's formula changes in place (ADR 0129), so a pinned
  version that reads one would still drift. Schedule and Publish refuse a version with a Score leaf,
  naming the leaf, until Scores keep versions themselves. Such a Segment can still be listed and
  counted. The other definitions a Condition names stay put already: a Tag is named by a name that
  cannot change, a Custom field's type is held by Definition use, and a Condition cannot name a
  Segment.
- **The Broadcast list shows the audience.** A Broadcast summary carries its Segment's id, current
  name and archive time, so the list names the audience without a read per row.

## Considered options

- **Keep the copies, and add a snapshot of the Segment's name.** Fixes what a report names, keeps
  every copy, its drift and the refresh. Rejected: a copy per use is the cost this ADR removes.
- **Lock a Segment's Condition once any use took it, forever.** The Condition would be the history.
  Rejected: every correction becomes a fork ("Buyers v2") that each draft and Automation is
  re-pointed to by hand, and the Segment list grows by one per change.
- **Lock it while an armed use holds it.** ADR 0065 rejected this: it ties a shared Segment to one
  send. After the send the lock lifts, so history would still need a copy.

Versions answer ADR 0065's objection: a Segment stays shared and editable, and an armed use keeps
the version it pinned.

## Prior art

No competitor found locks or versions a segment in use. Klaviyo, Braze, Iterable, Customer.io,
Mailchimp, HubSpot, Brevo and ActiveCampaign edit a segment in place and guard deletion instead: a
"used in" view, and a refusal to delete or archive one in use (Customer.io, HubSpot, Iterable) or an
archive that cascades to its campaigns (Braze). Mailchimp asks to re-add an edited segment to an
email; Klaviyo resolves a scheduled campaign's audience at Schedule by default, a membership
snapshot, not a frozen Condition.

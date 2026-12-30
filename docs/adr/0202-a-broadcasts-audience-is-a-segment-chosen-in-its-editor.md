---
build: done
---

# A Broadcast's audience is a Segment, chosen in its editor

## Context

[[0149-a-broadcasts-audience-is-chosen-explicitly-and-counted-before-it-is-armed]] made the audience of a
Broadcast always named at create: `segmentId` was required, and `null` was all Contacts, chosen as such. So a
null Segment meant everyone. Every reader of the audience then branched on it: the plan, the count, the Send cap
warning, the confirmation, the share outside the Sending window and the report each took one path for a Segment
and another for all Contacts.

The console makes a Broadcast from its name and its Channel, and opens its editor, where the rest is written in
a checklist; the audience belongs there. A draft whose audience is not chosen yet needs a value of its own, and
with `null` taken by "all Contacts" the only room left was a second column beside `segment_id`, which every rule
would have to read together with it.

A Segment whose Condition is empty already matches every Contact.

## Decisions

- **All Contacts is a Segment like any other**: one with no conditions, made, edited and archived as
  any Segment is. Nothing in the code tells it apart. A Workspace starts with no Segments; to send to
  everyone, a person makes the Segment once.
- **`segment_id` names the audience, and `null` is no audience chosen.** Create takes `segmentId` or leaves it
  out; left out, the draft names nobody. An update or a change of the Segment sets it. `null` is never all
  Contacts. Over `/api` a chosen Segment can be changed but not cleared, and an update that leaves it out keeps
  it; a `/site` update writes the whole Broadcast, so its `null` on a draft unchooses the audience
  ([[0203-a-console-form-edits-the-site-resource-as-it-is]]).
- **A draft with no Segment does not leave draft.** Send and Schedule refuse it (422, "choose the segment the
  broadcast goes to"). So a Broadcast past draft has a Segment and the version of it that Schedule pinned, and
  the plan always resolves Recipients from that version; a draft follows its Segment's latest
  ([[0316-a-segment-keeps-a-version-of-its-condition-for-each-edit-and-every-use-pins-one]]).
- **Every reader takes the one path.** The count, the Send cap warning, the confirmation and the
  share outside the Sending window are asked of the Segment's Condition; the share's request
  requires it. The report names the Segment.
- **The console asks for it in the editor.** The create dialog asks only for the name and the
  Channel. The To row lists the Workspace's Segments and links to making one; Send now and Schedule
  with no Segment open that row with its error instead of the confirmation.

ADR 0149's guarantee holds: leaving the field out never mails everyone, since nothing goes out until
a Segment is named, and the count the confirmation shows is always of that Segment.

## Considered options

- **A flag beside `segment_id`** (`audience_chosen`) for the draft not chosen yet. It keeps `null` as
  all Contacts and every branch that reads it, and adds a column every rule must read together with
  the Segment.
- **A system Segment of all Contacts in every Workspace**, made with it and locked against edits. It
  removes the branches too, but it is a special row with its own marker, protection and creation
  path; an ordinary Segment with no conditions already means the same.
- **Keep the audience in the create dialog.** It splits the writing of a Broadcast between the dialog
  and the editor, and leaves the `null` branches in place.

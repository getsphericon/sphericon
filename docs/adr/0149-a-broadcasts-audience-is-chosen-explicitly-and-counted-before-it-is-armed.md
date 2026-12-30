# A Broadcast's audience is chosen explicitly and counted before it is armed

## Context

On create, a Broadcast's `segmentId` was optional and its absence meant all Contacts, so the widest audience was
the one a caller got by saying nothing.

Nothing in the external contract said how many people a Broadcast would reach before it sent. The preview of a
Segment counted the Contacts its Condition matches, before Suppression and Unsubscribe, and the report's total
is known only once the Broadcast is sending.

An agent driving the app is expected to read back the audience and its size before it asks a person
to approve a send; a person approving in the console needs the same.

## Decisions

- **The audience is always named, and it is a Segment.** All Contacts is a Segment like any other, one with no
  conditions, and nothing in the code tells it apart. A Workspace starts with no Segments; to send to everyone, a
  person makes that Segment once.
- **`segmentId` left out, or `null`, is no audience chosen, never all Contacts.** Such a draft names nobody, and
  Send and Schedule refuse it. Over `/api` a chosen Segment can be changed but not cleared, and an update that
  leaves it out keeps it; a `/site` update writes the whole Broadcast, so its `null` on a draft unchooses the
  audience ([[0203-a-console-form-edits-the-site-resource-as-it-is]]). A Broadcast past draft therefore has a
  Segment and the version of it that Schedule pinned, and every reader takes one path. The same holds for a
  Broadcast series ([[0135-a-broadcast-series-makes-an-ordinary-broadcast-at-each-occurrence]]) and anywhere
  else a send's audience is chosen.
- **The console asks for the audience in the editor**, not in the create dialog, which asks only for the name and
  the Channel. Send now and Schedule with no Segment open that row with its error.
- **The count is the Recipients a send would take now**: the Contacts its audience matches who have a
  Destination on its Channel and pass Send-eligibility. It is the audience the Broadcast's own plan takes.
- **The external preview gives it.** The Segment preview of `/api` (and so MCP) takes an optional Channel and
  Integration and then also answers `recipients`, as `/site` does. It is no send, so for a Test inbox it leaves
  out who consented through a Captured message alone
  ([[0058-a-test-inbox-is-a-provider-the-send-path-does-not-know]]).
- **Schedule answers it.** The Broadcast Schedule returns carries `recipients`, counted when it was scheduled.
  Recipients are still resolved at send time from the version of the Segment that Schedule pinned
  ([[0316-a-segment-keeps-a-version-of-its-condition-for-each-edit-and-every-use-pins-one]]), so the figure is
  said to be the count at Schedule, not a promise.
- **The Broadcast's review carries it too** ([[0272-a-broadcasts-review-answers-all-that-schedule-would-say]]),
  with the size of the test share of a Split test
  ([[0152-a-broadcast-tests-its-variants-on-a-share-and-sends-the-winner-to-the-rest]]).
- **The console's Schedule dialog always shows it**, beside the authors and link hosts it shows
  already (ADR 0132), whether or not a Send cap applies.

## Considered options

- **A required `segmentId` whose `null` is all Contacts.** We did this and dropped it: every reader of the
  audience then took one path for a Segment and another for everyone, and a draft whose audience is not chosen
  yet had no value of its own.
- **A flag beside `segment_id`** (`audience_chosen`) for the draft not chosen yet. It keeps `null` as all Contacts
  and every branch that reads it, and adds a column every rule must read together with the Segment.
- **A system Segment of all Contacts in every Workspace**, made with it and locked against edits. It is a special row
  with its own marker, protection and creation path; an ordinary Segment with no conditions already means the same.
- **The audience in the create dialog.** It splits the writing of a Broadcast between the dialog and the editor.
- **An explicit audience object** (`audience: all | segment`). The same guarantee with a reshaped model, console
  and series.
- **Schedule takes the expected count and refuses a mismatch.** The console would fill it in from the
  figure it shows, so it would check nothing there; and the audience legitimately grows between
  Schedule and send (ADR 0065), so the margin would be invented. The count is given; asserting it is
  the caller's.
- **Keep all Contacts as the absent value** and rely on closed bodies. A caller who forgets the field,
  rather than misspelling it, still mails everyone.

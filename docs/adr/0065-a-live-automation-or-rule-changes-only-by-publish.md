# A live Automation or Rule changes only by Publish

ADR 0016 makes sending a second lock: an API token authors drafts, and only a send scope lets it send. Three edits got past
that lock (#748). Saving Steps on an active Automation changed what every later Enrollment did. Editing an
active Rule changed its Condition and Actions at once. A scheduled Broadcast resolved its Segment at send
time, so editing the Segment changed who received it. Each needed only a write scope. The same gap hurt people
in the console: every save of an active Automation went live, so a sequence edited Step by Step sent its
half-edited state.

The rule this ADR sets: **without a send scope, nothing can change the definition of an armed send.** An armed
send is an active Automation, an active Rule, a scheduled Broadcast or a published Broadcast series
([[0135-a-broadcast-series-makes-an-ordinary-broadcast-at-each-occurrence]]). Its definition is what decides
who receives mail and what the mail says. Data still changes who matches: applying a Tag, editing a Contact or
recording an Event stays authoring or ingest.

## Decisions

- **Every edit writes a draft; Publish makes it live.** A version holds the whole definition: an Automation's
  Trigger, sender and Steps; a Rule's Trigger events, Condition and Actions. An object has at most one live
  version and one draft. An edit writes the draft, rewritten in place until it is published; a live version is
  never rewritten, even when no Enrollment stands on it yet. The name and archiving stay on the object,
  outside the version.
- **Publish is send-class.** It makes the draft live and the object active; with no draft, it makes the live version active
  again. There is no separate activate.
- **Deactivate and Revert are authoring.** Deactivate stops new Enrollments or Firings and keeps the live
  version; an Automation's also ends the Enrollments in flight
  ([[0212-deactivating-an-automation-ends-its-enrollments]]). Revert drops the draft. It is not called
  Discard, which is how a row is removed (ADR 0049).
- **Active or inactive is the object's state; draft, live or superseded is a version's.** An object never
  published is inactive and has no live version.
- **Publish arms the sends, so it refuses what cannot send**: an Automation whose email step goes through a sender that is
  disabled or gone. A draft may name such a sender. Schedule of a Broadcast refuses alike.
- **In-flight work stays on its version.** An Enrollment stays on the version it began on. A Firing references
  the Rule version that fired and keeps no copy of the Actions.
- **`/site` and `/api` have one model**: both read the live version and the draft side by side, and an update writes only the
  draft.
- **A scheduled Broadcast pins the version of its Segment's Condition**
  ([[0316-a-segment-keeps-a-version-of-its-condition-for-each-edit-and-every-use-pins-one]]). Recipients are
  still resolved at send time, from the pinned version, so a Contact who matches after scheduling still
  receives it.

## Considered options

- **Refuse an edit of an armed object without the send scope.** It closes the hole with a status check, but
  leaves people editing live sequences, and needs a mark on requests from MCP, whose tool list cannot refuse
  an update that also edits drafts. The draft closes the hole by construction.
- **Lock a Segment while a scheduled Broadcast uses it.** It couples a shared Segment to one send.
- **A copy of the Condition in the Broadcast.** We did this and dropped it: each copy can drift from its Segment (ADR 0316).
- **Freeze the Condition when the Broadcast is authored.** A draft would stop following its Segment;
  scheduling is the moment a Broadcast is armed.
- **Move in-flight Enrollments to the newly published version**, as Iterable and Braze do. A Step an
  Enrollment stands on would move from under it.

A draft beside the live version with an explicit publish is the common shape: Iterable, Braze, Leanplum and Apteco Orbit have
it. Customer.io edits live campaigns in place.

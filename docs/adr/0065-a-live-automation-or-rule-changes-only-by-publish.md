---
status: accepted
---

# A live Automation or Rule changes only by Publish, and a scheduled Broadcast holds a copy of its Condition

> **Amended by [[0346-an-automation-does-not-start-on-segment-entry]]:** the Segment entry Trigger is removed.

> **Amended by [[0316-a-segment-keeps-a-version-of-its-condition-for-each-edit-and-every-use-pins-one]]:** a Segment keeps a version of its
> Condition for each edit, and a scheduled Broadcast pins one instead of holding a copy.

> **Amended by [[0303-an-automation-can-start-when-a-contact-enters-a-segment]]**
> A Segment entry Trigger arms a reviewed copy of its Condition.

> **Amended by [[0212-deactivating-an-automation-ends-its-enrollments]]:**
> Deactivate takes no choice and always ends the Enrollments in flight.

> **Amended by [[0150-a-sending-broadcast-is-cancelled-and-a-deactivated-automation-may-end-its-enrollments]]:**
> Deactivate takes a required `finish` or `end`; `end` moves every active Enrollment to `exited`.

> **Amended by [[0149-a-broadcasts-audience-is-chosen-explicitly-and-counted-before-it-is-armed]]:**
> Schedule answers the Recipients the Broadcast would take at that moment.

> **Amended by [[0135-a-broadcast-series-makes-an-ordinary-broadcast-at-each-occurrence]]:**
> a Broadcast series is a Versioned definition too, and its Publish is send-class.

ADR 0016 makes sending a second lock: an API token authors drafts, and only a send scope
(`automations:publish`, `broadcasts:send`, `emails:send`, plus `mcp:send` over MCP) lets it send.
Three edits got past that lock (#748). Saving Steps on an active Automation wrote a new version that
every later Enrollment began on, and its Trigger and Integration were plain columns of the
Automation. Editing an active Rule changed its Condition and Actions at once. A scheduled Broadcast
resolved its Segment at send time, so editing the Segment changed who received it. Each needed only
a write scope. The same gap hurt people on `/site`: every save of an active Automation went live, so
a sequence edited Step by Step sent its half-edited state.

The rule this ADR sets: **without a send scope, nothing can change the definition of an armed
send.** An armed send is an active Automation, an active Rule or a scheduled Broadcast. Its
definition is what decides who receives mail and what the mail says: an Automation's Trigger,
Integration and Steps; a Rule's Trigger events, Condition and Actions; a scheduled Broadcast's
Condition. Data still changes who matches: applying a Tag, editing a Contact or recording an Event
stays authoring or ingest, as before.

## Decisions

- **Every edit writes a draft; Publish makes it live.** An Automation version (ADR 0049) now holds
  the whole definition: Trigger, Integration and Steps. A Rule gets versions of the same shape:
  Trigger events, Condition and Actions. Each object points at its **live version**. An edit writes
  the **draft**, the one version above live, rewritten in place until it is published; a live
  version is never rewritten, even when no Enrollment stands on it yet. The name, the status and
  archiving stay on the object, outside the version.
- **Operations.** **Publish** (send-class, `automations:publish` and over MCP `mcp:send`) makes the
  draft live and the object active; with no draft, it makes the live version active again.
  **Deactivate** (authoring) stops new Enrollments or Firings and keeps the live version. **Revert**
  (authoring) drops the draft. There is no separate activate. The status is `active` or `inactive`;
  "draft" names only the draft version. An object never published is inactive and has no live
  version.
  (Amended by #2541: the object no longer points at its live version and draft. Each version carries
  its publication state, `draft`, `live` or `superseded`, and the database keeps one live version
  and one draft per object; the object's status is its activity state, `active` or `inactive`. The
  audit log names Publish, Deactivate and Revert by their own actions, `<entity>.publish`,
  `<entity>.deactivate` and `<entity>.revert`, where they were all updates.)
- **In-flight work stays on its version.** An Enrollment begins on the live version and stays on it,
  as ADR 0049 already had for the latest one. A Firing references the Rule version that fired and
  keeps no copy of the Actions.
- **Both surfaces, one model.** `/site` and `/api` read the live version and the draft side by side,
  and `Update` writes only the draft. People publish from the editor; the roles that may activate
  today may publish. A diff of draft against live is a later addition.
- **A scheduled Broadcast holds a copy of its Condition.** Schedule copies the Segment's Condition
  into the Broadcast, as an email Step copies a Template (ADR 0003). Recipients are still resolved
  at send time, from the copy, so a Contact who matches after scheduling still receives it. Unschedule
  drops the copy. The Segment reference stays as provenance only.

(Amended by #787: Publish arms the sends, so an Automation whose version going live has an email step
is refused, 409, while its Send route cannot send: the Integration it names is disabled or archived,
or the Workspace has no default. A draft may still name such an Integration. Publish without a draft,
which makes an inactive live version active again, is checked the same way. A Broadcast's Schedule is
refused alike.)

## Considered options

- **Refuse an edit of an armed object without the send scope.** Closes the hole with a status check,
  but leaves people editing live sequences and needs a mark on requests from MCP, whose tool list
  cannot refuse an Update that also edits drafts. Rejected for the draft model, which closes the
  hole by construction.
- **Lock a Segment while a scheduled Broadcast uses it.** Couples a shared Segment to one send.
  Rejected.
- **Copy the Condition when the Broadcast is authored.** Matches ADR 0003 more literally, but a draft
  Broadcast would stop following its Segment. Scheduling is the moment a Broadcast is armed, so the
  copy is taken there.
- **Move in-flight Enrollments to the newly published version**, as Iterable and Braze do. Rejected:
  ADR 0049 keeps an Enrollment on the version it began on, so a Step it stands on cannot move.

## Prior art

Draft-beside-live with an explicit publish is the common shape: Iterable ("Edit journey" makes a
draft version, Publish replaces live), Braze (one Canvas draft, applied or discarded), Leanplum
(Publish Changes / Discard Changes) and Apteco Orbit (draft version, Delete Draft Version reverts to
the last published one). Customer.io edits live campaigns in place, which is what sphericon did.

## Consequences

- ADR 0016's send-class list becomes Automation and Rule Publish, Email send, Broadcast schedule and
  unschedule. The send-class scope `automations:activate` is renamed `automations:publish` to match
  the operation it gates; it stays in the send group of the OAuth consent screen and brings `mcp:send`,
  and a migration moves the scope stored on existing API tokens and pending OAuth codes to the new
  name, so they keep the right. ADR 0054's Rule lifecycle (`draft`, `active`) gives way to the one above.
- A scheduled Broadcast no longer keeps its Segment in use. A Tag or Custom field named in a copied
  Condition, or in a live or draft version, still does.
- "Revert" is the verb for dropping a draft because Discard is the soft-delete mechanism (ADR 0049).

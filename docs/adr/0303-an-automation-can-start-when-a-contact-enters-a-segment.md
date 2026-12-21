---
status: superseded by ADR 0346 (an Automation does not start on Segment entry)
build: [3085, 3100, 3101, 3102]
---

# An Automation can start when a Contact enters a Segment

> **Superseded by [[0346-an-automation-does-not-start-on-segment-entry]]:** the Segment entry Trigger, its
> observations and its sweep are removed.

> **Amended by [[0316-a-segment-keeps-a-version-of-its-condition-for-each-edit-and-every-use-pins-one]]:** the Trigger pins a Segment version at
> Publish instead of copying the Condition; the recorded name and Revision and the refresh action go.

Extends ADRs 0029, 0065, 0126, 0127, 0132 and 0165. Applies
[[0301-the-contract-defines-each-system-event-and-where-it-can-be-used]].

A merchant wants to follow up when a buyer has gone 30 days without another purchase.
No incoming Event marks that moment. A query can answer who qualifies today, but it
cannot by itself distinguish a new match from an existing one or an edited definition.

## Observe only what an Automation asks for

- **Segment entry** is a Trigger alongside an Event and a date. A Segment remains a
  named Condition evaluated on demand. There is no Workspace-wide subscription to
  membership changes. No `segment.entered` or `segment.exited` Event, Rule, webhook or
  per-Segment activity history. Observing a different set of Automations must never
  change the Events counted by the Segment itself.
- Select a saved Segment. Copy its Condition and record its id, name and revision in
  the reviewed draft. Publish arms exactly the reviewed copy with the usual send
  authority. A changed source requires explicit refresh to take its new Condition.
  Show when it differs. Edits, renames and archive leave a published copy intact.
  Refuse new selections of an archived Segment. Apply Definition use to every reference
  in the copy. A mutable referenced definition that can change the predicate must also
  be frozen or rejected at Publish. Never silently follow a new Score formula.
- Keep the prior verdict only for active observations. Reuse the Condition compiler,
  the jobs and clock used for date occurrences, and the Enrollment entry checks. The
  verdict belongs to the Trigger. Lists, counts and Broadcasts always run the Segment's
  own current query. No second audience store. Identical evaluations may share work
  inside the same Workspace. Keep baselines and deduplication specific to each Automation.

## What counts as entry

- Start with a silent baseline on activation, reactivation or changing the Condition.
  A Publish changing only Steps while continuously active preserves the observation.
  Record a consistent cutoff and account for intervening writes before enabling
  reactions. Display initialization until caught up. Never send to the initial matches.
- A previously observed false followed by true counts once. A new Contact created
  live starts outside. Unknown establishes no edge in either direction. On return
  from unknown, baseline silently. A match that disappears between observations can
  be missed. This Trigger promises observed transitions, not every intermediate write.
  For an immediate individual action use an Event Trigger.
- Evaluate changes to referenced data and changes due to time. Target observation
  within 24 hours. Use the Condition's own boundaries and time zone. In the purchase
  example require at least one prior purchase as well as zero in the rolling window.
  Without the first test a person who never purchased also qualifies. A purchase at
  the inclusive lower bound still counts. A later purchase before entry cancels the
  candidate. Leaving after enrollment does not itself exit the Enrollment.
- Backfill, historical Import, Merge, stitching prior history, recomputation and a
  write under the send lock update the baseline silently. Treat administrative
  deactivation exits the same way. Preserve the source of a
  change through deferred evaluation, including the Automation chain. A dirty flag
  alone is insufficient. If changes were coalesced and the cause cannot be established,
  refresh silently. An unrelated later write cannot turn a silent crossing into a
  live entry.
- For a clock crossing, evaluate the same data at the previous and current observation
  times. Require a false-to-true transition caused by the passage of time over eligible
  inputs. Preserve origin through expiry, including on dates and rolling windows.
  An expired historical or send-locked fact cannot itself start a flow. If the
  decisive boundary cannot be attributed safely, do not enroll. Require support for the purchase
  example above. Refuse an unsupported
  Condition at Publish with the offending leaf identified. Never approximate it with
  a less restrictive predicate.
- At entry serialize against the Contact's changes, recheck the current active version,
  observation and match, and consume the transition once together with the entry or
  recorded skip. A stale or duplicate worker cannot re-enter. Deactivation invalidates
  outstanding observations. Erasure removes them. A missed interval longer than 24 hours
  establishes a fresh silent baseline and exposes the gap to the operator. Never replay
  a backlog of stale campaigns. A Trigger whose predicate includes a message outcome
  forbidden for direct entry cannot use that outcome to drive an entry indirectly.
  At Publish reject Event leaves that fail the catalogue's Start check, including
  via nested definitions. Counts in ordinary Segments remain unaffected.

## Enrollment

Use the observation time as the beginning, with an empty triggering Event. Record
the source Segment revision and observation time in the path. There is no Enrollment
key or direct entry through a Rule or Enroll step. Use `once` by default. Under `again`
a fresh observed false then true is required after leaving, subject to the active
Enrollment check, cooldown and cycle guard. A skipped transition is consumed. Merely
waiting out a cooldown while still inside creates no entry. Preserve the chain that
caused entry. An Automation cannot trigger itself by changing a Tag, even through
another Automation. Continue to enforce Send eligibility at each Step.

Verify an empty baseline, existing matches, a new live Contact, inactivity at the exact
boundary, a new purchase racing the worker, loss of tracking permission, silent writes
and their expiry, editing the source, republishing, stale work, retries, re-entry and
Erasure. A global membership feed would require durable transitions even for unused
Segments and a definition of what every edit means to outside subscribers. The selected
Trigger keeps that cost and authority with the Automation that requests it.

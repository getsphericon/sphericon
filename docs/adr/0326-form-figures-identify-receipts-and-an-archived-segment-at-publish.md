---
status: accepted
build: [3363, 3365, 3366]
---

# On-site form figures, Identify receipts and an archived Segment at Publish

Amends [[0095-on-site-form-figures-are-kept-in-a-daily-rollup-and-forms-take-no-attribution]],
[[0295-event-sources-use-platform-adapters]] and
[[0316-a-segment-keeps-a-version-of-its-condition-for-each-edit-and-every-use-pins-one]].

Three rules the code and the ADRs stated differently.

- **A Confirmation counts on the day its form was filled in** (ADR 0095), in that day's version and
  device: a day's Confirmations then compare with that day's submits, and a past day may still grow while
  its Confirmations arrive.
- **A change of the Workspace's time zone is not re-counted** (ADR 0095): the day of the change mixes the
  two zones, and every day before and after it is whole.
- **A successful Identify's receipt is kept 30 days**, the window of every receipt (ADR 0215), not seven
  (ADR 0295): a platform's retry within it applies nothing again.
- **Publishing an Automation whose entry Trigger names an archived Segment is refused**, as scheduling a
  Broadcast and publishing an On-site form are, when the Publish would pin a new version of it (ADR 0316).
  A Publish that keeps the version the live Automation already pins is allowed: a use that is live keeps
  its Segment through an archive.

---
status: accepted
build: [2000]
terms: [Live Events, Recent activity]
---

# Live Events and Recent activity

> **Amended by [[0423-the-menu-keeps-one-place-for-each-thing-and-a-channel-adds-no-entry]]:** Live Events is under Activity with Messages, and Recent activity is a tab of
> People in Analytics.

A developer checks what reached the Workspace. A marketer checks which Contacts acted.
The same purchase can arrive twice today and belong to yesterday's report.

**Live Events** is the standalone entry in Workspace navigation for debugging incoming
browser and server tracking, including Identify and Backfill. Workspace Members can inspect
the last 24 hours of attempts, newest receipt first, and pause updates to inspect a payload.
Show each item in a batch with its outcome and request association. Show retries individually
and identify recognized duplicates. When the Workspace is known but the body cannot be parsed,
show one request error and discard the body. Provider delivery callbacks belong to message history.

Show submitted JSON and rejection reasons. Omit authorization headers and tokens from storage.
For an identity token, expose its presence and verification outcome. Support filtering by source,
action or Identify, and outcome, and lookup by visitorId, subjectId or clientEventId.
Erasure removes attempts attributable to the Contact, including rejected attempts.

**Recent activity** moves under Analytics. The top-level Activity entry is replaced by Live Events.
For the chosen Report day, show each Contact once with their latest qualifying action and its time,
most recent first. Selecting the Contact opens its existing history. This view needs neither an
action count nor a separate details screen.

Use occurrence time in the Workspace time zone. Identify can attribute earlier anonymous actions
to the Contact on their original days. Count recognized human actions such as a purchase,
page visit, form click, close or submission, email open, message link click, reply or unsubscribe.
Apply the existing Machine engagement classification to opens and clicks. Automatic form displays,
message delivery, Identify itself, subsequent store updates to an order and arbitrary custom
actions do not qualify. A purchase keeps its time even when reported later by the shop's server.

---
build: [2000]
terms: [Live Events, Recent activity]
---

# Live Events and Recent activity

A developer checks what reached the Workspace. A marketer checks which Contacts acted. The same purchase can arrive twice
today and belong to yesterday's report, so one list cannot answer both. The two are separate views, each with its own
clock. The menu has them apart too (ADR 0423): Live Events is under Activity, Recent
activity is among the reports.

**Live Events** debugs incoming browser and server tracking, including Identify and Backfill.

- It shows the last 24 hours of attempts, newest receipt first: every item of a batch with its outcome, each retry
  on its own, and the recognized duplicates marked. Provider delivery callbacks are not here, they belong to message history.
- It shows the submitted JSON and the reasons of a rejection. Authorization headers and tokens are never stored; for an
  identity token only its presence and the outcome of its verification are. When the Workspace is known but the body cannot
  be parsed, there is one request error and the body is discarded.
- Erasure removes the attempts attributable to the Contact, rejected ones included.

**Recent activity** shows, for a Report day, each Contact once with their latest qualifying action, most recent first.

- It goes by the time the action occurred, in the Workspace time zone. A purchase keeps its time when the shop's server
  reports it later, and Identify can attribute earlier anonymous actions to the Contact on their original days.
- Only recognized human actions count: a purchase, a page visit, a form click, close or submission, an email open, a click
  on a message link, a reply, an unsubscribe. Machine engagement is told apart as in every report. An automatic form
  display, a delivery, Identify itself, a store's later update of an order and an arbitrary custom action do not count.

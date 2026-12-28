---
status: accepted
build: [2879, 2881]
---

# The Contacts of a Segment are erased by hand

> **Amended by [[0316-a-segment-keeps-a-version-of-its-condition-for-each-edit-and-every-use-pins-one]]:** the erasure pins the Segment's
> version at its start, and its Audit log entry names that version instead of the Condition.

> **Amended by getsphericon/sphericon#3948:** the job also erases a selection of the Contacts list ("A
> selection of the Contacts list" below).

> **Amended:** the job is called a Bulk erasure (GLOSSARY). A module of its own, `contacts/bulkerasure`, owns its
> states, batches and counts; the use case `contacterasure` works a batch, each Contact by its own Erasure. The tables keep the
> names `segment_erasures` and `segment_erasure_candidates`.

> Amends [[0021-gdpr-erasure-and-export]] (an Erasure is of one Contact, in one
> transaction) and answers the purge [[0215-facts-are-never-deleted-by-age]] left open.

## Context

Facts are never deleted by age, and an Erasure takes one Contact. A Workspace that must not keep people
it lost touch with years ago has no way to let them go. The law asks for a justified period and a means of
deletion; it names no schedule.

What "inactive" means differs by Workspace: a customer who buys every month and never clicks is not. A
Condition already says it, with clicks, Orders and any other Event.

## Decisions

- **An Owner or Admin erases the Contacts of a Segment in the console.** The page shows how many there are,
  and the person types that number to confirm.
- **In the console only.** `/api` and MCP erase one Contact at a time: one call must not empty a Workspace.
- **The Contacts are fixed at the confirmation, and each is checked again before it goes.** Only one that was
  in the Segment then and is in it still is erased. One who joined later is not, and one who came back is kept.
- **Each is an Erasure as it is today**, in a transaction of its own: the opt-outs and Suppressions survive,
  a `contact.erased` Event is recorded and its webhook is delivered.
- **It is a background job in batches** ([[0144-background-work-runs-per-workspace-in-batches-that-persist]]) that a person may stop. What is erased
  stays erased. One runs per Workspace at a time.
- **The job runs with the access of the person who confirmed it.** Each batch checks that they are still in the
  Workspace, not Deactivated, and may still erase Contacts; otherwise the job stops, as a person's stop does.
- **The Audit log has one entry for the job**: who, the Segment's Condition, and the counts of the erased and
  the kept.
- **There is no schedule.**

## A selection of the Contacts list

The bar of the Contacts list's selection erases it by the same job: the Contacts ticked on the page, or
with "Select all" everything the list's filters match. The typed number, the console only, the one
running job a Workspace, the access of the person who confirmed, the batches and the stop are as above.

- **The people are chosen, not a rule.** Their ids are fixed at the confirmation, and each is erased if it is
  still there. The filter is not checked again and not kept: its text search can hold a person's address,
  and the job must not store what it erases. A Contact who stops matching the filter meanwhile is erased; who
  must be kept once they come back is described by a Segment.
- **The Contacts list shows the running job**, a Segment's too, with its counts and its stop, so a reload loses
  neither.
- **Its Audit entry is `contact.erasure`**: who, and the counts. It names no Segment and does not say what the
  filter was.

## Considered options

- **A purge on a schedule with its own clock of inactivity.** Everything that counts as a sign of life has to be
  in the clock, and a mistake erases paying customers with no one watching. Reconsidered when a Workspace asks.
- **Erasing whoever is in the Segment when the job reaches them.** The person confirmed a number, not a rule.
- **An undo period.** It would keep the personal data an Erasure removes.

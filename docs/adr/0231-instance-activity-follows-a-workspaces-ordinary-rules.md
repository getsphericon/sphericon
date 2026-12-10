---
status: accepted
build: none
terms: [Internal Contact]
---

# Instance activity follows a Workspace's ordinary rules

> Amends [[0225-staff-choose-a-workspace-for-instance-activity-events]]: replaces how the facts
> reach the Activity Workspace, when a selection takes effect, the refusal to delete the Activity
> Workspace, and its "Identity and deletion" section.

ADR 0225 records how Users and Workspaces adopt the app as Events in a Workspace Staff select. It
was built as exceptions to the rules every Workspace follows: a recording path of its own through
the event bus, Events kept in part when their Contact goes, and a Workspace that cannot be deleted
while it is selected. The Instance is meant to use that Workspace as any customer uses theirs, so
that what it records about its own Users meets the rules a customer meets.

## Decision

- **Ordinary events, one ordinary consumer.** The module that owns each fact of ADR 0225 publishes
  it as an ordinary domain event (a Workspace created, a Sending domain verified, an Automation
  created or published, a Broadcast created or started sending; the Sign-up facts already are).
  Instance activity is one consumer of those events (ADR 0101), as the Notices are. It records
  each fact in the Activity Workspace through the ordinary Event intake, the one Collect uses. The
  event bus, the intake and Erasure know nothing of Instance activity.
- **The selection is read when a fact is handled.** A selection takes effect for facts handled
  after the change. A fact handled in the moments after Staff change the Workspace goes to the new
  one.
- **The Activity Workspace is deleted like any other.** Deleting it clears the selection and stops
  collection, and the Instance audit log records the change. Staff need not clear the selection
  first.
- **An Internal Contact links the Instance's User exactly.** What the Instance records about one
  of its Users is attached to an Internal Contact: a Contact that refers to the User by a foreign
  key. Only the Instance sets that reference; no API, import, tracker or form can, and neither
  `/api` nor an export shows it. A Workspace holds at most one Internal Contact per User. The
  Instance finds it by that reference alone: it has no `subject_id`, so a Workspace's own
  `subject_id` values, which mean that customer's users, never meet a User ID. Its Contact source is
  `instance`.
- **User deletion erases the User's Internal Contacts first.** User deletion runs an ordinary
  Erasure of each Internal Contact of the User, in every Workspace that holds one, and then deletes
  the User. The foreign key refuses the opposite order. The User's activity Events go with their
  Contact, as any Contact's Events do. A fact the system caused with no User keeps its Event, which
  has no Contact.

A record the Instance makes about one of its own entities refers to that entity exactly, never
through the alias keys a Workspace uses for its customers' people. Later records of that kind
follow the Internal Contact.

## Considered options

- **Match the User by `subject_id` inside the Workspaces that were ever selected.** It needs a
  history of selections and guesses: in a Workspace that also tracks its own customers, a
  customer's `subject_id` can equal a User ID.
- **Mark a whole Workspace as internal.** Contacts the Instance records and Contacts the same
  Workspace tracks itself would share it, and nothing would tell them apart.
- **A User reference on every Event.** An Event belongs to its Contact and goes with it, so the
  reference on the Contact suffices.
- **Delete the User first, then erase.** A reference to a deleted User would point at nothing
  until the erasure ran. A cascade would delete the Contact row past the steps of Erasure.
- **Keep the activity facts of a deleted User without identity.** It kept adoption counts, at the
  price of an Erasure that differs from every other Workspace's.

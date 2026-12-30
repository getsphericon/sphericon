---
build: [2373, 2374, 2375, 2376]
---

# Staff choose a Workspace for Instance activity Events

An Instance can record how Users and Workspaces adopt the app. Ordinary Workspace Events provide
the raw facts for later analysis. The [event journal](0116-the-event-journal-retains-explicit-anonymous-replay-inputs.md)
keeps publication metadata and serves a separate purpose.

## Destination and access

A Staff member selects one existing Workspace in the Staff console. Collection is off until Staff
makes that choice. This is a core Instance setting in both Modes under
[ADR 0063](0063-every-instance-has-a-staff-console-and-sign-up-is-always-open.md). The console
explains that anyone with permission to read Events in that Workspace can read the collected
Events. Existing Memberships determine access. The Instance audit log records setting changes.

The selection is read when a fact is handled, so it takes effect for facts handled after the change. Clearing
the selection stops collection, and choosing a different Workspace sends new facts there. Already recorded
Events stay in their original Workspace. The selected Workspace is deleted like any other: that clears the
selection and stops collection, and the Instance audit log records the change. Explicit selection gives Staff
control over who can read the data, independently of which Workspace happens to verify a Sending domain.

## Facts to collect

The module that owns each fact publishes it as an ordinary domain event, and Instance activity is one consumer of
those events. It records each fact through the ordinary Event intake, the one Collect uses
([[0231-instance-activity-follows-a-workspaces-ordinary-rules]]).

| Fact                      | When it occurs                                                                                                       |
| ------------------------- | -------------------------------------------------------------------------------------------------------------------- |
| Sign-up started           | A Sign-up creates an Unverified User. Requests for another verification link leave that fact unchanged.              |
| Email confirmed           | The User proves the address during Sign-up.                                                                          |
| Workspace created         | The Workspace and its first Owner Membership are created.                                                            |
| Sending domain verified   | A Sending domain moves to verified.                                                                                  |
| Automation created        | The Automation is created with its initial draft.                                                                    |
| Automation published      | Publish makes a draft live or reactivates the live version. Record whether the Automation was active before Publish. |
| Broadcast created         | The Broadcast is created.                                                                                            |
| Broadcast sending started | The Broadcast enters `sending`, whether through Send or a scheduled job.                                             |

Each record carries its occurrence time and, where applicable, the source Workspace ID and the
object ID. Record each occurrence once, including later successful Publishes of the same
Automation. Reports can count occurrences or distinct objects from these records. Schedule,
delivery to individual recipients and retries of the same job leave the Broadcast start count
unchanged. The event list and properties are explicit so that recipient data, message content and
credentials stay outside the projection.

## Identity and deletion

When a User performs the action, the Event belongs to their Internal Contact in the selected Workspace: a Contact
that refers to the User by a foreign key only the Instance sets. It has no `subject_id`, so a Workspace's own
`subject_id` values never meet a User ID. The projection copies no email address. A system action yields one
Event for the source Workspace with no Contact. For example, a Sending domain verified by a
background check yields one Event for the Workspace regardless of how many Owners it has.

User deletion first erases each Internal Contact of the User, in every Workspace that holds one, by an ordinary
Erasure. The User's activity Events go with their Contact, as any Contact's Events do. A fact the system caused
with no User keeps its Event.

## Considered options

- **Rules of its own for the activity Workspace**: a recording path of its own through the event bus, a Contact
  found by the User ID as `subject_id`, Events kept in part after a User deletion, and a Workspace that could not
  be deleted while selected. We did this and dropped it: the Instance is meant to use that Workspace as any
  customer uses theirs, and a customer's `subject_id` can equal a User ID.

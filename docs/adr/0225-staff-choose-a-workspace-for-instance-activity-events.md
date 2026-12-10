---
status: accepted
build: [2373, 2374, 2375, 2376]
---

# Staff choose a Workspace for Instance activity Events

> **Amended by [[0231-instance-activity-follows-a-workspaces-ordinary-rules]]:** the facts are
> ordinary domain events recorded by one ordinary consumer, a selection takes effect for facts
> handled after it, the selected Workspace is deleted like any other, and an Internal Contact,
> erased by an ordinary Erasure before its User is deleted, replaces "Identity and deletion".

An Instance can record how Users and Workspaces adopt the app. Ordinary Workspace Events provide
the raw facts for later analysis. The [event journal](0116-the-event-journal-retains-explicit-anonymous-replay-inputs.md)
keeps publication metadata and serves a separate purpose.

## Destination and access

A Staff member selects one existing Workspace in the Staff console. Collection is off until Staff
makes that choice. This is a core Instance setting in both Modes under
[ADR 0063](0063-every-instance-has-a-staff-console-and-sign-up-is-always-open.md). The console
explains that anyone with permission to read Events in that Workspace can read the collected
Events. Existing Memberships determine access. The Instance audit log records setting changes.

Selection takes effect for facts that occur after the change. Clearing the selection stops
collection, and choosing a different Workspace sends new facts there. Already recorded Events
stay in their original Workspace. Workspace deletion requires Staff to clear or change the
selection first. Explicit selection gives Staff control over who can read the data, independently
of which Workspace happens to verify a Sending domain.

## Facts to collect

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

When a User performs the action, link the Event to their Contact in the selected Workspace using
the User ID as `subject_id`. The projection copies no email address. A system action yields one
Event for the source Workspace with no Contact. For example, a Sending domain verified by a
background check yields one Event for the Workspace regardless of how many Owners it has.

User deletion removes the projected Contact and the Event's links and identity snapshots in every
Workspace that received the User's projected Events. The recorded action, occurrence time and
non-personal object and Workspace IDs survive. This extends User deletion specifically to the
Contact that this projection created.

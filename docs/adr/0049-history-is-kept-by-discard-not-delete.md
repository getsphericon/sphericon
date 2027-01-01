# History is kept by Discard, not by delete

Rows were removed physically, and that broke history. Deleting an Automation took its Enrollments with it: the record of who
was enrolled and why a run failed. Deleting a Broadcast removed its Recipients, from which its figures are
derived. Deleting a Segment left a Broadcast pointing at a row that no longer existed, so it failed at send
time. Editing an active Automation's steps moved the step an in-flight Enrollment stood on.

## Decisions

- **How a row leaves depends on its kind**, never on its past. Work a person comes back to is archived.
  Configuration that other rows refer to is discarded: hidden, kept and never restored. Configuration that
  nothing refers to is deleted outright, and the Audit log is its trace. Which kind is which is in
  [[0100-archive-is-not-discard]].
- **Facts are neither archived nor discarded**: an Event, an Outbound message, an Audit entry, a Suppression.
  A Contact's are not deleted by age either
  ([[0215-facts-are-kept-and-a-visitor-nobody-identified-is-forgotten]]), but for an Edition's
  retention of the Audit log. An Erasure removes them, and a refusal of Engagement tracking removes the opens and clicks
  it covers ([[0120-engagement-tracking-is-consented-per-destination]]).
- **A Suppression is lifted, not deleted.** The row stays with the moment it was lifted, and refuses nothing.
  It is a fact, so it is never hidden, and a lifted row does not hold the destination: the unique index covers
  the standing ones only.
- **Removal is a method of the generated scoped client** (ADR 0017). A kind that is archived or discarded has
  no `Delete`. Only list queries hide such a row. A read by id sees it, because it is still addressed: a sent
  Broadcast's report is viewed, tracking and provider callbacks arrive for it, an Erasure has to reach it.
  Physical removal is for the erasure of a Workspace.
- **What uses a row blocks its removal; nothing cascades.** The answer is 409, naming what uses it: work that
  will still send ([[0099-live-use-is-what-will-still-send-and-upkeep-skips-a-deleted-row]]), or a definition
  that names it. Use is not only an id column: a Broadcast that
  names no sender uses its Channel's default, and a Sending domain is used through a From address.
- **An Automation's steps are versioned, and an Enrollment stays on the version it began on**
  ([[0065-a-live-automation-or-rule-changes-only-by-publish]]).
- **A unique index leaves archived and discarded rows out**, or such a row would hold its name for ever.

## Considered options

- **An ent interceptor and hook** (the soft delete of ent's own examples): it hides rows from every query and
  turns `Delete` into an update. It is global and implicit, and a physical delete needs a flag in the context.
  Ours hides only in list queries and makes a hard delete a different method.
- **A `status` value `archived`**: a sent Broadcast must stay `sent` while archived.
- **One mechanism for Archive and for Delete.** We did this and dropped it (ADR 0100).
- **Deleting old archives automatically**: one more way to lose history.
- **Refusing to edit steps while an Automation is active**: it does not fix an Enrollment that stands on a
  step the edit moves, and it stops the owner fixing a live Automation.

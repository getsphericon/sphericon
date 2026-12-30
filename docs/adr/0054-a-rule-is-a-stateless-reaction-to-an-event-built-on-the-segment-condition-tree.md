# A Rule is a stateless reaction to an Event, built on the Segment's Condition tree

A Workspace could react to an Event only by building an Automation: a sequence with an Enrollment, a version and an entry
policy, even to "tag a Contact who clicked this link" or "tell the CRM". A **Rule** is the light primitive for that: when any
of its Trigger events is recorded for a Contact and its Condition holds, its Actions run at once. Anything with a delay, a
message to the Contact or a sequence stays an Automation. The Rule belongs to the core, like Segment and Automation.

## Decisions

- **One condition language.** The Segment's rule tree (ADR 0029) is the **Condition**, and it is shared: a
  Segment is a named Condition and a Rule holds one. Only a Rule's may also test the triggering Event's own
  properties, by a property test whose subject is `trigger`
  ([[0181-a-conditions-shape-is-typed-by-the-place-it-is-used]]). It runs in Postgres with the rest of the
  tree ([[0180-a-property-test-runs-in-postgres-as-one-sql-json-path]]). A customer's property keys have no
  catalogue: any key is valid when saved, and a missing key or a value of another type makes the test false,
  not an error.
- **Stateless and forward-only.** No Enrollment, no delay, no message to a Contact. The Condition is evaluated
  when the Event is handled, against the Contact's current data. A Rule fires on every matching Event; "once
  per Contact" is a Condition plus an apply-Tag Action. A Rule acts only on Events recorded at or after its
  activation.
- **What triggers a Rule.** A customer's action, or a System event that the catalogue allows for a Rule
  ([[0301-the-contract-defines-each-system-event-and-where-it-can-be-used]]). An Event with no Contact, a
  machine Event (ADR 0053) and an Event that a Rule's Action published trigger none, so Rules never chain. An
  Action marks what it publishes as caused by the Rule. Mail from an Automation that a Rule enrolled in is
  caused by that Automation, and the Automation's own bounds hold it
  ([[0127-an-automation-may-enroll-a-contact-again-one-enrollment-at-a-time]]).
- **Rules for one Event are independent**, with no order between them.
- **At most once per Event, executed off the bus.** The bus consumer stores the Event's row and queues an
  evaluation, so a Condition that counts the Trigger event's action counts this Event too. For each Rule whose
  Condition holds, the evaluation writes a **Firing**, unique on the Rule and the Event, and queues its
  Actions in the same transaction, so a redelivered Event does nothing twice. A Rule whose Condition is false
  leaves no Firing.
- **Actions run in order, each independent.** The result of each is stored on the Firing, and a failed one
  does not cancel the others. An HTTP call outlives the job: it is retried as an HTTP step is (ADR 0039), the
  Actions after it do not wait for it, and the Firing finishes when it has its result. What an Action has
  nothing to do with is a skip, not a failure: an inactive Automation, or an entry its policy refuses.
- **The Actions are those a Step has too**: apply and remove a Tag, set a field, record an opt-out, call HTTP, enroll in an
  Automation, notify Members ([[0125-an-automation-sets-a-field-enrolls-elsewhere-and-notifies-members]],
  [[0277-an-opt-out-is-an-action-and-never-a-custom-field]]).
- **A Rule is versioned, and changes only by Publish**
  ([[0065-a-live-automation-or-rule-changes-only-by-publish]]). It is deleted, not archived, and its Firings
  are kept ([[0098-a-rule-is-deleted-not-archived]]); they go with their Contact on erasure (ADR 0021).
  Deactivating it stops new Firings; an HTTP call of an existing one runs to its end. A dry run on a stored
  Event shows what would fire, also for a draft, and runs and writes nothing.
- **Limits.** 20 Actions in a Rule, of which at most 5 call a URL, and 100 groups and tests in a Condition,
  those of its filters included. The bound on a Condition holds wherever one is saved, a Segment and an Event
  matcher's filter too. There is none on the number of Rules.

## Considered options

- **A rule engine library (GoRules ZEN, CEL, expr).** Our conditions already read the database through the
  scoped client and the Workspace's catalogue, which an in-memory engine does not, and it would be a second
  language beside the Segment's. ZEN is also a Rust core behind native bindings.
- **A Rule as a one-step Automation.** An Enrollment, a version it stays on and an entry policy are the wrong semantics for
  "every matching Event".
- **A Rule that replaces the Automation's Trigger.** It gives no action outside a sequence, which is the point.
- **A delay, or a "run at the date in a property" Action.** It makes the Rule stateful, and an Automation by another name.
- **Testing the triggering Event's properties in Go.** We did this and dropped it: every operator was written
  twice, in Go and in SQL (ADR 0180).

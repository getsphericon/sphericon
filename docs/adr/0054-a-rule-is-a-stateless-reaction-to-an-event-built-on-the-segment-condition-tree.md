---
status: accepted
---

# A Rule is a stateless reaction to an Event, built on the Segment's Condition tree

> **Amended by [[0301-the-contract-defines-each-system-event-and-where-it-can-be-used]]**
> Rule triggers must be allowed for that use in the System event catalogue.

> **Amended:** the bound on the size of a Condition is 100 groups and tests, twice what it was, and a
> Segment's Condition, which had none, has it too.

> **Amended by [[0277-an-opt-out-is-an-action-and-never-a-custom-field]]:** a Rule gains the Record opt-out Action.

> **Amended by [[0215-facts-are-never-deleted-by-age]]:** Firings are never deleted by age; Erasure removes them with their Contact.

> **Amended by [[0180-a-property-test-runs-in-postgres-as-one-sql-json-path]]:** a `trigger:<key>` test is no longer folded in Go: the triggering Event's
> properties reach the query as a `jsonb` parameter and the test runs there as an SQL/JSON path, so
> the operators have no Go arm. **Amended by [[0181-a-conditions-shape-is-typed-by-the-place-it-is-used]]:** the test is a property leaf whose subject is
> `trigger`, not a `trigger:` prefix, and only a Rule's tree type admits it.

> Amended by [[0098-a-rule-is-deleted-not-archived]]: a Rule has no Archive; Delete discards one
> with Firings and purges one without.

> **Amended by [[0125-an-automation-sets-a-field-enrolls-elsewhere-and-notifies-members]]:** a Rule
> gains the Set field and Notify Actions, which an Automation has as Steps too. "No email Action"
> below means no message to a Contact: a Notify mails Members, and it outlives the Actions job as an
> HTTP call does, without being awaited.

> **Amended by [[0126-an-automation-starts-on-a-date-and-waits-until-a-local-time]]:** the enroll
> Action cannot target an Automation with a date Trigger.

> **Amended by [[0127-an-automation-may-enroll-a-contact-again-one-enrollment-at-a-time]]:** the enroll
> Action follows the target version's entry policy, and an Event's envelope also carries the
> Automations its chain passed through, which a Rule's handling keeps on what it publishes. "The
> once-ever Enrollment bounds it" and "a Contact already enrolled" below now read: the entry policy,
> one active Enrollment at a time and the cycle guard bound it, and what they refuse is a skip.

> Amended by [[0065-a-live-automation-or-rule-changes-only-by-publish]]: a Rule is versioned, an edit
> writes a draft, Publish makes it live, and the lifecycle is `active` and `inactive`.

> **Amended by #749:** the Rules consumer stores the Event's row (the idempotent `Persist` the
> persist consumer also runs) before it queues the evaluation, so the row of the Event that fired a
> Rule exists when its Condition is evaluated, and an `event` leaf counting the Trigger event's
> action counts it. `trigger:<key>` leaves still read the properties the envelope carries.

> **Amended by #750:** a `number` leaf (`gt`, `gte`, `lt`, `lte` against a JSON number) compares a
> `trigger:<key>` property as well as a number Custom field, and its operators are a second shared
> table: a jsonpath filter on the SQL side and a Go comparison on the Event side, with a test running
> the same cases, negated or not, through both. A property that is not a number (text, a boolean,
> null, a list) makes the leaf false. The `date` and `dateWithin` leaves take only a datetime Custom
> field: an Event's properties have no type.

A Workspace could react to an Event only by building an Automation: a sequence with an
Enrollment, a version and a once-ever fence, even to "tag a Contact who clicked this link" or "tell
the CRM". A **Rule** is the light primitive for that: when any of its Trigger events is recorded for
a Contact and its Condition holds, its Actions run at once. Anything with a delay, an email or a
sequence stays an Automation. The Rule belongs to the core (AGPL), like Segment and Automation.

## Decisions

- **One condition language.** The Segment's rule tree (ADR 0029) is named **Condition** and is
  shared: a Segment is a named Condition and a Rule holds one. A Rule may also test the triggering
  Event's own properties (`trigger:<key>`), allowed only in a Rule. The Event's row may not exist
  yet when a Rule is evaluated (the bus's persist and Rule subscribers are independent), so these
  leaves are evaluated in memory against the properties the envelope carries, and folded into the
  tree as constants; what remains compiles to the same ent predicates as a Segment's. Property
  keys have no catalogue (they come from ingest): any key is valid when saved, and a missing key
  or a value of another type makes that leaf false, not an error. No expression engine and no
  second language.
- **Stateless and forward-only.** No Enrollment, no delay, no email Action. The Condition is
  evaluated when the Event is handled, against the Contact's current data. A Rule fires on every
  matching Event; "once per Contact" is a Condition plus an apply-Tag Action. An Event with no
  Contact, a machine Event (ADR 0053) and an Event an Action published trigger no Rule. An Event
  published by an Action carries a causation marker on its envelope, stamped by the Action (none
  publishes an Event today). Mail from an Automation a Rule enrolled is caused by that Automation,
  not by the Rule; the once-ever Enrollment bounds it. Rules for one Event are independent, with no
  order between them.
- **At most once per Event, executed off the bus.** Like the Automation trigger, the bus consumer
  only enqueues an evaluation job (Contact, action, the envelope's id and properties). The job loads
  the active Rules for that action, evaluates each Condition, and for each that holds writes a
  **Firing** (unique on Rule and the envelope's id, the `source_id` persist uses, so a redelivered
  Event does nothing twice) and enqueues its Actions job in the same transaction
  (`events.Bus.EnqueueIn`). A Rule whose Condition is false leaves no Firing. The Actions job runs
  them in order, each independent: its result is stored on the Firing and a failed Action does not
  cancel the others. An HTTP call is the one Action that outlives the job: it is recorded `pending`
  and runs as a job of its own on the HTTP steps' queue, retried as an HTTP step is (ADR 0039: days,
  `Retry-After` honoured), so the Actions after it do not wait for it, and the Firing finishes when
  the last pending Action has its result. Enrolling into an Automation that is not active, or a
  Contact already enrolled, is recorded as skipped, not as a failure.
- **Actions today:** apply Tag, remove Tag, HTTP call (its template sees the Contact and the
  triggering Event), enroll in an Automation. Adding one is a new implementation of the Action seam;
  `internal/rules` imports none of the modules the Actions call.
- **Lifecycle.** `draft` and `active`; deactivating stops new Firings; a pending HTTP call of
  an existing Firing still runs to its end. A Rule has Firings, which are history, so removing one is Archive (ADR 0049) and only a
  Rule with no Firings is purged. A Tag, Segment or Automation used by an active Rule is not removed
  (`inuse`). A Firing is analytical: it expires with the retention window (ADR 0019) and goes with
  its Contact on erasure (ADR 0021). A dry run on a stored Event shows what would fire and runs and
  writes nothing.
- **Limits and access.** A cap on the Actions in one Rule (20, of which at most 5 call a URL) and on
  the size of a Condition (100 groups and tests, those of its filters included), none on the number of
  Rules. The one bound holds wherever a Condition or an Event matcher's filter is saved: a Segment, a
  Rule, a Branch, a Wait for event, a Trigger, an exit, a goal and a Result; a stored one is read
  whatever its size. A Rule acts only on Events recorded at or
  after its activation, so activating one never reaches back into the log; a dry run ignores that
  and tries a draft. Rules are Audited (ADR 0022) and edited by the roles that edit an Automation.
  They are reachable on `/site` and the external API, and so on MCP (ADR 0016).
- **Shape.** `internal/rules` takes a `*ent.Scoped` and holds no raw client; the shared tree and
  its compiler are one package used by Segment and Rule.

## Considered options

- **A rule engine library (GoRules ZEN, CEL, expr).** Rejected: our conditions already read the
  database through the scoped client and the Workspace's catalogue, which an in-memory engine does
  not, and it would be a second language beside the Segment's. ZEN is also a Rust core behind
  native bindings (zen-go ships `cgo.go`, and its platform list excludes linux-musl), where
  `internal/emaildoc` avoided cgo on purpose.
- **A Rule as a one-step Automation.** Rejected: an Enrollment, a version and a once-ever fence
  are the wrong semantics for "every matching Event".
- **A Rule that replaces the Automation's Trigger.** Rejected: it gives no action outside a
  sequence, which is the point.
- **A delay or a "run at the date in a property" Action.** Rejected: it makes the Rule stateful and
  an Automation by another name.
- **A separate library or module now.** Rejected: one consumer, and the core is tied to ent and the
  scoped client; the narrow package surface keeps extraction cheap later.

## Consequences

- Segment's stored `rule query` is renamed Condition in the contract, the schema and the glossary;
  greenfield, so no compatibility layer.
- Tag operations publish no Event today; chains stay impossible until they do, and an Action that
  starts to publish one must stamp the causation marker.
- Event-side leaves are evaluated in Go while Contact-side leaves run in SQL: one operator table
  serves both, and a test runs the same cases through each.

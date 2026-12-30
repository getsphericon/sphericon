---
build: [1549, 1551, 1552, 1616]
---

# A Trigger, exit or goal matches an Event by its action and properties

An Automation version names Events for its Trigger, its exit events and its goal event. By action alone they are too
wide. A goal of "the Contact got the Tag `qualified`" matches every `contact.tagged`, so one Automation cannot
signal another precisely (ADR 0125). An Automation for one Score cannot start on `contact.score_reached` of that
Score alone (ADR 0129). And an exit on a failed order and a goal on a paid one are the same action.

A Rule reads its triggering Event's properties in its Condition (ADR 0054). ADR 0122 kept entry
conditions on a Contact out of the Automation: entering only when a Condition holds is a Rule's job.

## Decision

- **A Trigger, each exit event and the goal event is an Event matcher: an action and an optional
  filter on that Event's properties.** For example `contact.tagged` where `tag` is `qualified`,
  `contact.score_reached` where `score` is `readiness`, `order.created` where `status` is `failed`.
  A date Trigger (ADR 0126) has none.
- **The filter says which Event, never which Contact.** It holds only tests of the Event's properties, the property
  leaves a Rule's Condition has (`eq`, `neq`, `contains`, `beginsWith`, `null`, `notNull` and the number
  comparisons) under `and`, `or` and `not`, a test of a list by one element
  ([[0282-a-property-test-reads-a-list-by-one-element-that-passes-a-filter]]), and for a message's System event the
  Broadcast or Automation that sent it; no Contact field, Tag, Score or history. A test on the Contact stays a
  Rule's, with its Enroll Action, as ADR 0122 decided. A property the Event lacks, or holds with another type, fails
  its test, as in a Rule, so a `not` over it matches. The tests are two-valued, and Postgres runs them
  ([[0180-a-property-test-runs-in-postgres-as-one-sql-json-path]]).
- **A System action has typed keys and a list of the uses it may serve**; a customer Event's property keys have no
  catalogue and are checked for form only
  ([[0301-the-contract-defines-each-system-event-and-where-it-can-be-used]]).
- **An Event that fails a Trigger's filter is no entry**: it enrolls no one and is not counted as a
  skipped entry (ADR 0127). Everything else about matching stays: by Contact, a machine open or
  click and loaded history never count, exit and goal Events count from the Enrollment's beginning.
- **Exit events and the goal may share an action with different filters.** An Event that matches both the goal and an exit event reaches the goal: it is the outcome the Automation works for.
- **The Trigger may share an action with an exit or goal event too**, since an Enrollment keeps the id of the Event that began it and that Event never ends it. A Trigger on `contact.tagged` where `tag` is `trial` and a goal on `contact.tagged` where `tag` is `qualified` is the case this decision is for; a goal on the Trigger's own matcher means "did it again".
- **A filter that names a definition is Definition use**: the `tag` of `contact.tagged` and
  `contact.untagged`, the field of `contact.field_changed`, the `score` of `contact.score_reached`.
  The property is `tag`, `key` and `score` respectively. Such a Tag, Custom field or Score cannot be removed while a kept Automation's live version or draft names it. A save that names one not in the catalogue is refused at the test that names it, and the editor offers them from it rather than as free text; a Tag is never renamed, so the name stays its own.
- **A Broadcast, an Automation or an On-site form it names is not Definition use**, and may be archived: each keeps its
  row and its Events. Only one the Workspace does not have is refused. A Condition's `event` test takes the same filter,
  by the same rules ([[0153-a-conditions-event-test-filters-the-events-it-counts-by-their-properties]]).
- **A Tag with a filtered goal is the precise signal between Automations**, so there is no record-Event Step (ADR 0125).
- **A Wait for event awaits matchers too**, and keeps its full Condition beside them (ADR 0124): it decides the path
  of a running Enrollment, where the Contact's data matters. Its refusal to await an exit or goal Event applies
  when the awaited action is one an exit or goal matches with no filter; with filters it is allowed, and an Event
  that matches both ends the Enrollment, as an exit or goal Event does wherever the Enrollment stands. Exit on a
  reply stays an option of the version (ADR 0131): no filter can name the Enrollment that sent the email.

## Considered options

- **A full Condition on the Trigger.** It is the entry condition ADR 0122 kept out of the Automation,
  a second way to say what a Rule with an Enroll says.
- **A record-Event Step.** ADR 0125 rejected it; a filtered matcher closes the gap it was for.
- **Evaluating the filter in memory, in Go.** Every operator would be written twice, in Go and in SQL (ADR 0180).
- **A Rule that tests the Event's `score` and enrolls**, for an Automation of one Score. We did this and dropped it: the
  Trigger filters.
- **Exit winning over goal on one Event.** The Event is the outcome the author named as the goal;
  counting it as a dropout would hide conversions.
- **Matching on Contact data in exit and goal.** An exit is about what happened, not who the Contact
  is now; a Branch tests the Contact.

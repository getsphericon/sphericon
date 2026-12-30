---
build: [1774, 1775, 1776, 1777, 1778, 1779, 1780, 1781]
terms: [Set field, Enroll step, Notify]
---

# An Automation sets a field, enrolls elsewhere and notifies Members

An Automation's Steps sent, waited, changed Tags, called HTTP, branched and ended. Three things marketers ask
an Automation to do had no Step: write what it learned onto the Contact ("plan = pro"), hand the Contact to
another Automation at a point of its path, and tell someone on the team ("a lead from the pricing page wants a
demo").

They were done around the model: a Tag stood in for a value, a Tag step plus a Rule on `contact.tagged`
for the hand-off, and an HTTP step to Slack for telling the team, which covers no team without a chat tool.

## Decision

### A Step and a Rule's Action are one set

- **Set field, Enroll and Notify are Steps of an Automation and Actions of a Rule**, as apply and remove Tag,
  HTTP and Record opt-out are ([[0277-an-opt-out-is-an-action-and-never-a-custom-field]]). A Step's values
  come from the Enrollment's `event`; a Rule's from the Event it fired on.
- **No Step records an Event.** An Event is what a customer or a provider reports; what an
  Automation does is already published as `contact.tagged`, `contact.field_changed` and
  `automation.*`. One Automation signals another by a Tag, on which a goal, an exit or a Trigger can
  filter ([[0133-a-trigger-exit-or-goal-matches-an-event-by-its-action-and-properties]]).
- **No Step adds to a number.** A Score is computed from Events and attributes, never counted
  ([[0129-a-score-is-computed-from-events-and-attributes-never-kept-as-a-counter]]).

### Set field

- **It gives one Custom field a value or clears it.** The value is either a literal, checked against the
  field's type when the version is saved, or a copy of one property of the Enrollment's `event` (`plan` from
  `event.plan`), of an awaited Event (ADR 0136) or of an HTTP step's response
  ([[0161-an-http-steps-json-response-is-kept-for-later-steps]]). Core fields are not written: a name, a
  locale or a time zone comes from the person or from Identify.
- **The field is picked from the catalogue.** A Step never creates one by use; declared-by-use stays
  ingest's (ADR 0006).
- **It is the `system` actor's change**, as a Tag step's is (ADR 0022), and it records
  `contact.field_changed` only when the value changes.
- **A value that does not fit is a skip, not a failure.** When the source lacks the property, or holds
  it with a type the field does not read, the Step is recorded as skipped with that reason and the
  Enrollment moves on, as a skipped send does. No data arrived; nothing broke.
- **The field is in Definition use** while a kept Automation's live version or draft, or a Rule's,
  names it, so the Removal check refuses to remove it or to retype it, and `contacts` asks
  `automations` as it asks `segments`, `rules` and `broadcasts` (ADR 0102). An older version an
  Enrollment still stands on holds nothing: its Set field on a field that is gone is a skip.

### Enroll

- **It enrolls the Contact in another Automation's live version, and the current Enrollment goes
  on.** An author who means a hand-off follows it with an End step.
- **The new Enrollment begins when the Step runs**, not when the first Automation's triggering Event
  occurred, and carries a copy of the first one's `event` and nothing else of it. Beginning at the older moment would let an
  exit or goal Event recorded in between end it as it is made. A Rule's Enroll is unchanged: its
  Enrollment begins when the Event it fired on occurred (ADR 0054), since nothing lies between.
- **An inactive target, or an entry its Entry policy refuses, is a skip**, as the Rule Action's is
  (ADR 0054). So is an entry whose chain already passed through the target, which ends a cycle
  ([[0127-an-automation-may-enroll-a-contact-again-one-enrollment-at-a-time]]). A version cannot enroll
  in its own Automation; the save is refused.
- **An Automation with a date Trigger cannot be the target**
  ([[0126-an-automation-starts-on-a-date-and-waits-until-a-local-time]]).
- **The target is held as a Rule's Enroll holds it today** (ADR 0099, ADR 0100): the live version
  of an active Automation that enrolls in it keeps it from being archived, and the refusal names that
  Automation; an inactive one holds nothing. A Publish that names an archived target is refused. Two
  Automations that enroll in each other are archived by deactivating one first.

### Notify

- **It mails chosen Members of the Workspace about the Contact.** The recipients are Memberships,
  never addresses: a Member who leaves stops getting it, and no Notify reaches someone outside the
  Workspace. Memberships are not in Definition use; removing one always works. Any Member may be
  chosen, since every Role reads Contacts; a Permission to read them, if one is added, would bound
  the choice.
- **It is a Notice, sent through the System sender**, in a fixed frame: which Automation or Rule, which
  Contact, and a link to the Contact. The author adds a short plain text that can name the Contact's fields,
  `event`, an awaited Event and an HTTP step's response, never free HTML, so a Step cannot turn the Instance's
  own sender into a sender of the Workspace's mail.
- **What a Contact supplied is rendered as inert text.** A name or an Event property comes from
  ingest, so in the mail it is escaped, never turned into a link and cut to a fixed length; a value
  cannot put a link or markup into mail from the sender that carries verification and reset mail.
- **Notify has a volume cap.** A Rule fires on every matching Event, so a Workspace's Notify
  Notices are capped per hour by an Instance setting. One over the cap is a skip with that reason,
  counted, and the Workspace's Needs attention shows it while it lasts. The count takes no lock: two
  moves at once may pass the cap by a few, and it is a safety valve, not a promise to a person.
- **An Instance with no outbound mail has no System sender**, so a version with a Notify cannot be
  published on it.
- **A Notify whose Members have all left is a skip.** A Notice that fails to deliver does not fail
  the Enrollment: it is sent off the Step.
- **A Notify counts against no Send cap**: it goes through the System sender, not an Integration (ADR
  0067).
- **Slack, Teams and other chat tools stay with the HTTP step.**

### Run once

- **Every new Step commits its effect with the Enrollment's move**, as a Tag step does: the field write, the
  new Enrollment and the Notify are written in the transaction that moves the Enrollment on, so a Step that
  lost a race does nothing and a restarted worker does nothing twice. None of the three is fenced (ADR 0046):
  an exit after the move cannot recall a Notice already queued, and a field write or an Enrollment is a data
  change, not a message.
- **A Rule's Actions run once per Firing** (ADR 0054): a Set field writes in the Actions job. Like
  an HTTP call, a Notify outlives the Actions job; unlike one, its delivery is not awaited and never
  fails the Firing.
- **A Notify is a record and an event that Notice delivery answers**, as every Notice is
  ([[0105-a-notice-is-a-reaction-to-a-domain-event-and-an-event-need-not-belong-to-a-workspace]]). The record
  is unique on the Enrollment and the Step, or the Firing and the Action, so one Notify is sent once, the cap
  has something to count, and an Erasure finds what names the Contact. The event names Memberships, never
  addresses, so a Member who left in between gets nothing.
- **Erasure deletes the Contact's Notify records and every Notice not yet sent that names the
  Contact**, since a queued Notice holds the Contact's values. A Notice already sent is the Member's mail.

## Considered options

- **A record-Event Step.** It would let one Automation signal another precisely, but it makes the
  app the author of Events that read as the customer's. A Tag and a filter on it are the precise signal.
- **Set field creating a field by use.** A typo in a Step would create a field and give the Segment
  builder a field no one meant.
- **Failing the Enrollment on a missing property.** A Step without data is the same case as a
  send without a Destination, which moves on.
- **Enroll by a Tag and a Rule on `contact.tagged`.** It works, but the hand-off is invisible on
  the canvas, and the Rule fires on every Tag and filters in its Condition.
- **The new Enrollment beginning at the first one's triggering Event.** Events between would end it
  at once.
- **Notify to any address, or through the Workspace's own Sending domain.** Any address makes it a
  sender of the Workspace's mail outside Outbound send, with no Contact, no consent and no
  Suppression; the Workspace's domain mails Contacts, and a Member is not one.
- **No Notify, the HTTP step only.** It leaves a team without a chat tool with no way to hear of a
  lead.

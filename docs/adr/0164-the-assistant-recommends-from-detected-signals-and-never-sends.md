---
status: accepted
build: [1467, 2737, 2802, 2803]
---

# The assistant recommends from detected signals and never sends

> **Revised before it was built, again** (#1467): a Recommendation is an action it proposes, backed
> by a signal, never an observation alone. What is broken is an item of Needs attention, which has its
> own page, and a figure that moved is its report's; neither is a Recommendation. So the detector of
> Needs attention items is gone, and a Trigger that went quiet is an item of Needs attention
> (ADR 0073), not a detector. Two detectors remain, each with a proposal that needs no model: a Segment
> the assistant writes. The assistant as an Author with no Member is built with them, not with the
> model, and `accepted` is part 1's.
>
> **Revised before it was built** (#1467): the switch names the protocol, endpoint host and model, as
> ADR 0139's now does, and the assistant with no Member is the author set by the job's context. The
> detectors are a closed list in an order of priority, each with its rule; there is no rate detector in
> the core and no daily pass besides the one job that runs them; a Recommendation, keyed by detector and
> object, is the only state they keep; a sent Broadcast is no longer a detector.
>
> **Split before it was built** (#1467, #2737): the detectors, the Recommendation, its Segment and
> Dismiss need no model and no switch, and without the model a Recommendation's text is a fixed
> sentence per detector with its figures and report links. The switch gates only what the model
> writes: the rationale and the drafts of messages.

> Extends [[0139-workspace-skills-and-inline-intents-on-an-instance-configured-model]] from intents a
> Member asks for to Recommendations the assistant makes on its own.

## Context

ADR 0139 runs inline intents on a model the Instance configures: a Member asks, the model sees
definitions and figures but never a Contact, and fills a draft the Member saves. Nothing looks at a
Workspace's figures unasked, so a segment going cold, or a list carrying Contacts who have not clicked
for half a year, is noticed only by someone who looks.

What is broken already has a place: Needs attention (ADR 0073, ADR 0209), a live read of facts with
no state, which a Member cannot dismiss. A Recommendation that repeated an item would put the same
fact in two places with two lifecycles. A figure that moved is a report's: "clicks fell" asks a
Member to work out what to do, which is what a Recommendation should save them.

The practice expected of an agent driving an email platform is to ask before acting by default, to widen
autonomy only for narrow and reversible tasks, to leave strategy and the final send to a person, and to
prove what an optimisation adds with a held-out group, never with last-touch credit. The app is an
author, never a sender, for any agent (ADR 0132), and a Control group can measure what marketing adds
(ADR 0163).

In the prior art, vendors that show both keep what is broken apart from what to do (Klaviyo's flow
alerts beside its suggestions, HubSpot's issues view), and the rule-found suggestions that need no
model propose an audience or a structure, not copy (Omnisend's fixes, Klaviyo's sunset segment).
Deliverability guidance sets no single window for an unengaged Contact: Spamhaus gives 3 to 12
months and asks for a permission pass before any suppression, and after Apple's Mail Privacy
Protection a click, not an open, is the signal to read.

## Decisions

### A Recommendation

- **A Recommendation is an action the assistant proposes, backed by a signal**: what it observed,
  with the figures and links to the reports it rests on, and the Segment it wrote for the proposal. A
  signal with nothing to propose makes none. Its status is `open`, `accepted` once a Member schedules
  a Broadcast or publishes an Automation that sends to its Segment, `dismissed` with an optional
  reason, or `expired` 14 days after it was made with nothing done. It is not a notification, not a
  task and not an item of Needs attention.
- **Its Segment is a real Segment the assistant writes**, not a draft state of one: a Segment sends
  nothing, and what guards a send is the review at Schedule and Publish, which shows who last changed
  the Segment (ADR 0132). The job writes it as the assistant with no Member, set by the job's context
  and never by a field of the write (ADR 0139), so the lists' `authorKinds` filter finds it. Its name
  and description are in the Instance's language. When a Recommendation is dismissed or expires and
  no Broadcast or Automation uses its Segment and no Member has changed it, the Segment is discarded
  (ADR 0049); otherwise it stays, as any Segment does.

### When the assistant looks

- **Detectors decide when; each proposes a Segment by a fixed rule.** A detector is a fixed rule over
  figures the app already has, one of a closed list, in this order of priority:
  1. **Unengaged Contacts to sunset**: at least 200 Contacts whose engagement is known, each created
     at least 365 days ago, sent at least 5 messages in that time, and with no click in the last 365
     days. A year is where the guidance starts: M3AAWG reads an address inactive for 12 months as a
     possible recycled spam trap, and Spamhaus asks a sender to start a sunset at one year and tighten
     it later; earlier cooling is the second detector's. Clicks only, never opens and never a machine click (ADR 0053); a Contact whose engagement
     is unknown is left out (ADR 0123). Its object is the Workspace. It proposes a Segment of those
     Contacts, and its sentence says to try to re-engage them first, sent in parts over several days
     and never to the whole group at once, and to stop mailing those who still do not respond; it
     suppresses no one.
  2. **A Segment whose engaged share fell**: among the Contacts in a Segment a Broadcast went to in
     the last 30 days, the share who clicked a message in the last 30 days against the share who
     clicked in the 30 days before, read as two Conditions with their unknown results left out of
     both the count and the base (ADR 0123), so an untracked Contact moves neither. Clicks, never
     opens, and never a machine click (ADR 0053). It fires on a fall of a quarter or more over at
     least 200 Contacts whose engagement is known. A Segment whose own Condition tests engagement is
     left out, read from its leaves: "no click in 30 days" would fall by construction, and the
     Segments the detectors write are left out with it. Its object is the Segment. It proposes a
     Segment of the cooled Contacts: the Segment's Condition as it is on the day, copied, since a
     Condition cannot name a Segment, with "clicked a message 31 to 90 days ago" and "clicked no
     message in the last 30 days". Its description names the Segment it was copied from and the day.

  Why it fired is a rule anyone can read; with the model (#2737) it also writes the rationale and the
  drafts of the messages.

- **One daily job per Workspace runs every detector**, in the order above, on River in batches that
  persist (ADR 0144). Each reads live figures; nothing is snapshotted for it. No new service. The
  same job first expires open Recommendations 14 days old.
- **A Recommendation is its own memory.** A detector's firing is keyed by the detector and its object
  (the Workspace, a Segment). It makes no Recommendation while one of that key is open, nor for 30
  days after one was closed, whether accepted, dismissed or expired, so a lasting condition is raised
  again at most once a month.
- **What is broken is not a detector.** An item of Needs attention stays on its page. Help with an
  item from the model is an inline intent on it (ADR 0139), not a Recommendation.
- **A Trigger that went quiet is a degraded item of Needs attention** (ADR 0073), read live like
  every item: a live Automation whose Trigger is an Event matcher, which matched no Event in the last
  7 days after at least 10 in the 28 days before. A match counts whether it enrolled or was skipped,
  read from the Enrollments begun by an Event and from the skipped entries, so an audience used up by
  `once` or a cooldown is not silence. A date Trigger is left out. Its object is the Automation. An
  Automation whose matched Events of the 28 days before all came through Event sources that are a
  **Quiet Event source** now is no item of its own: the source's item lists it, so one cause is one
  item.
- **A sent Broadcast is not a signal.** Its outcome is its report's, and what to send next is a
  Member's call from it; a Recommendation per send would crowd out the signals above.

### What it may do

- **It writes Segments, never sends.** At most 5 Recommendations are open at once unless the Workspace
  changes it, so they never flood, and neither do their Segments. At the limit, a firing of a detector
  of higher priority than the lowest open Recommendation expires that one and takes its place; any
  other firing makes none. The assistant never schedules, publishes, activates or sends: accepting is
  a Member doing that with its Segment, through the gates every send has.
- **The model is added on top (#2737).** `suggest`, the default, has the model write the
  Recommendation's rationale; `draft` also makes drafts of messages to its Segment (a draft Broadcast,
  an inactive Automation). Data and consent are as in ADR 0139: the Instance's model, definitions and
  figures only, never a Contact, the Workspace's Skills included. An owner turns it on with a switch
  of its own, since it runs unasked, under `intents:manage`, naming the protocol, endpoint host and
  model accepted, as ADR 0139's does. Its tokens count in the same metric and under the same daily
  cap as the inline intents. With the switch off, the detectors, the Segments and Dismiss work as
  above.

### What it learned

- **An accepted Recommendation shows the outcome of what was sent** (#2737): a link to the Broadcast
  or Automation a Member sent or published to its Segment, that object's own figures, and, while a
  Control group is on, the comparison of the groups for the period. It claims no incremental revenue
  of its own: one Recommendation's share cannot be isolated without a group of its own. The report of
  Recommendations shows how many were accepted and what the accepted ones led to.

### Who else sees it

- **The API and MCP read Recommendations and may dismiss them** (authoring). Only the assistant inside the
  app makes them. Accepting needs no operation of its own: it is the Schedule or Publish to the
  Segment, which is send-class already.

## Consequences

- Recommendations, their two detectors and the Segments they write, the Workspace's limit, and,
  with the model, its switch, level and report.
- The assistant is an Author with no Member before the model is (ADR 0139).
- Needs attention gains a Trigger that went quiet (ADR 0073).
- Glossary: **Recommendation**.

## Rejected

- **A Recommendation for an item of Needs attention**: the same fact in two places, one dismissable;
  ADR 0209 rejected showing them together for the same reason.
- **A Recommendation with no proposal** ("the engaged share fell"): a report's figure with a card
  around it.
- **A draft state of a Segment**: every place that picks a Segment, the API and MCP would learn it,
  for an object that sends nothing on its own.
- **A Condition that names a Segment**, so the cooled Segment follows its source: a new leaf for one
  detector; the copy names its source and day.
- **Suppressing the unengaged**: the guidance asks for a permission pass first, and suppression is a
  Member's call.
- **An always-on agent loop**: unbounded cost, and reasons no one can audit.
- **A level that schedules or sends within a budget**: the final send stays a person's, whatever the
  record of earlier Recommendations.
- **Incremental revenue per Recommendation from attribution**: last-touch credit, which overstates what
  marketing adds.

---
status: accepted
build: [3541]
---

# An Automation does not start on Segment entry

> Supersedes [[0303-an-automation-can-start-when-a-contact-enters-a-segment]].

## Context

The Segment entry Trigger (ADR 0303) starts an Automation when a Contact's verdict against a Segment
goes from outside to inside. No Event marks that moment, so the Automation keeps a verdict for every
Contact of the Workspace and sweeps them all to find the crossings. That costs more than any other
Trigger:

- one stored observation per Contact for each Automation, and a sweep that reads every Contact;
- the guarantees of ADR 0303 around it: the silent baseline, the gap and time zone rebaseline,
  attributing a clock crossing to the passage of time, and invalidating a sweep in flight;
- as built, it accepts only two Segment shapes (a combination of Tags, and "did an action before and
  not within N days") and refuses the rest at Publish;
- the sweep runs one transaction per Contact and never finishes past a few thousand Contacts (#3538).
  Making it work at scale means rebuilding it as a set-based sweep.

The first shape is nearly what an Event Trigger on `contact.tagged` already does. The second, ADR
0303's own example of a buyer who has not purchased in 30 days, is an Event Trigger on the purchase
followed by a Wait for event on the same action with a 30-day timeout, whose `timed_out` path holds
the message. The one difference: a purchase during the wait ends the Enrollment, and does not start
a new 30-day wait, because the Contact still had an active Enrollment when it arrived.

## Decision

The Segment entry Trigger is removed, with everything that existed only for it:

- the Trigger kind in both contracts and the console;
- the Segment observations, the Segment fields of the occurrence cursor, the Segment entry cause of a
  Skipped entry and of an Enrollment's path, and the sweep of the date tick;
- an Automation's pin of a Segment version: a Segment is in use by Broadcasts, Broadcast series and
  On-site forms (ADR 0316).

An Automation starts on an Event or a date. A Branch, a Wait for event and a Broadcast still read
Segments as before.

## Consequences

The occurrence cursor serves date Triggers only. Starting an Automation on a Segment, if it comes
back, is designed again as its own decision, from a sweep that finds the crossings with one set-based
statement and enters only those Contacts, not from this Trigger's per-Contact sweep.

---
status: accepted
build: [2847, 2848, 2851]
---

# An opt-out is an Action, and never a Custom field

> Amends [[0054-a-rule-is-a-stateless-reaction-to-an-event-built-on-the-segment-condition-tree]] and
> [[0125-an-automation-sets-a-field-enrolls-elsewhere-and-notifies-members]] (one more Action and Step) and
> [[0270-the-customers-server-lifts-only-the-opt-outs-it-recorded]] (one more `via`).

## Context

A customer's system often says that a person turned marketing off by an Event of its own. A Rule can write
that into a Custom field, and cannot record an Unsubscribe. A field stops nothing: every Automation and
Segment has to test it, and one that forgets mails a person who refused. The call that does record an
Unsubscribe defaults to `broadcasts` on email, so a customer who means "no marketing" and names no source
leaves every Automation mailing.

## Decisions

- **Record opt-out is an Action of a Rule and a Step of an Automation**, with one body: a Channel and a
  Sending source of it. It records an Unsubscribe for the Contact's Destination on that Channel, with all
  that an opt-out by any other route does. A Step recording an email opt-out completes and the
  Enrollment advances. Covered email sends are skipped, and a matching exit Event ends the
  Enrollment.
- **There is no Action that lifts one.** Only the person does, with the exception ADR 0270 makes for an API
  token (ADR 0121).
- **Its `via` is `action`**, and an API token does not lift it. The Event that fired it may be the person's
  own word. A customer who wants a box that works both ways clears and ticks it through the API.
- **It takes over a standing `api` opt-out**, as any other route does, and no other.
- **A Contact with no Destination on the Channel is a skip with its reason**, not a failure, as a Set field
  with no value is. An opt-out that already stands is done.
- **Recording an Unsubscribe on email through the API names its Sending source.** It has no default:
  `broadcasts` is too little for a customer who means all marketing, and `everything` too much for one who
  means a newsletter, and neither mistake shows. On SMS and Telegram `everything` is the only source and
  stays the default.

## Considered options

- **A default of `everything` on email.** It errs toward silence, but the customer cannot undo what a person
  or an older integration recorded by it, and nothing says it happened.
- **A reserved Custom field the send path reads.** It is lost when a Contact is deleted and imported again,
  which is why an opt-out is keyed by Destination (ADR 0001).

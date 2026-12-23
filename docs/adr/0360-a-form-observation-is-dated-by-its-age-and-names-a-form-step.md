---
status: accepted
build: done
---

# A Form observation is dated by its age and names a Form step

> Amends [[0356-a-collect-batch-answers-each-event-and-reads-its-time-as-an-age]] (the age of a time covered
> `/collect/events` only) [[0095-on-site-form-figures-are-kept-in-a-daily-rollup-and-forms-take-no-attribution]]
> (no step funnel) and
> [[0313-an-on-site-form-branches-on-questions-and-the-server-picks-its-form-result]] (the daily rollup
> was to gain the Form step as a dimension).

## Context

The tracker on customers' sites outlives a release (ADR 0036), so `/collect/onsite-form-observations` takes
its shape before the first one. It dated an observation by the time it arrived, so a retried one could fall
on the wrong day; it named the step by an enum of two, which a graph of Form steps (ADR 0313) does not fit;
and it could not say that a step was reached.

## Decisions

- **An observation's time is its age**, as an Event's is (ADR 0356): `sentAt` and `occurredAt` are required,
  and the client sets `sentAt` again on every attempt. The System event and the day of the figures take
  that time, never earlier than the version's publication: the age picks the day of a rollup that is kept.
- **The observation names its library** (`library`), as a batch does; its `context` is the Form
  response's, which a Form submit shares. It is not written to the Event's properties.
- **`step` is a Form step id**, a string the version must hold. Until the content is a graph, those are
  `capture` and `success`.
- **`shown` and `closed` name the start step only.**
- **`reached` counts a step in a rollup of its own** beside the daily figures, per Workspace, form, version,
  day, device and Form step. It changes no daily figure, publishes no System event and touches no Contact, and keeps no response context.
  An event receipt counts a repeated `clientEventId` once.
- **The browser sends `reached` once per Form step per filling**, and for a later step only when it
  reported the start step, so a funnel holds no more results than starts.

## Considered options

- **A step column in the daily figures** (rejected): every other figure would be split by a step it does
  not have.

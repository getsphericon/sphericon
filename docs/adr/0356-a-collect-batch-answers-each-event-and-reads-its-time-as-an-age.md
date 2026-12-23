---
status: accepted
build: done
---

# A collect batch answers each Event, and an Event's time is read as an age

> Amends [[0025-rate-limiting-hybrid-store-workspace-key]] (an Event over its size cap refused the whole
> batch, before the decoder ran).

> **Amended by [[0360-a-form-observation-is-dated-by-its-age-and-names-a-form-step]]:** an On-site form observation's time is read as an age too.

## Context

The code that calls `/collect` lives on customers' sites and outlives a release (ADR 0036), so what its
contract gets wrong stays. Three things were wrong. One refused Event cost every other Event of its batch,
after the ones before it were already recorded. `occurredAt` was the browser's clock taken as it was, so a
wrong clock put Events in the future or in another year. And an Identify was refused whole for a phone a
visitor mistyped beside a good email.

## Decisions

- **`POST /collect/events` answers `200` with a result per Event**, as `POST /events` does (ADR 0104): an
  Event refused for its action or its size does not affect the others, and its refusal is final. A failure
  of the Instance answers the whole request `5xx`, and the client sends the same Events again.
- **`clientEventId` is required**, since sending a batch again is safe only when each Event has one.
- **An Event's time is its age.** A batch carries `sentAt`, the client's clock as each attempt leaves; the
  Event happened at the time of receipt less `sentAt - occurredAt`. A wrong clock moves nothing, a queued
  Event keeps its age, and an Event dated after `sentAt` happened when it was received.
- **An action's length is checked per Event**, so the contract states it in words: a bound of the schema
  refuses the body. Everything else the schema bounds is written by the client's library, not by the site.
  A NUL character still refuses the body, whoever wrote it: the decoder never sees one.
- **The size cap counts the Event as JSON, its properties as sent**, once decoded; the cap of the batch
  still stands before the decoder.
- **A batch and an Identify name their library** (`context.library`), so an Instance can tell an old
  caller from a new one. Nothing reads it yet: a caller that is out there without it could never be given it.
- **An Identify leaves out a phone that does not parse** when another key names the Contact, and Live
  Events says so. It answers `204`, as the other calls with nothing to say.
- **The error catalog lists the codes `/collect` sends**, and no longer those of a License, of an expired
  link, of an undeclared property (this surface skips one, ADR 0148) or of a development server's schema.
- **A page may read `Retry-After`** and keeps a preflight's answer for two hours.

## Considered options

- **Refuse the whole batch and name the bad Events** (rejected): every client has to resend the rest, and
  one that does not loses them.
- **Refuse a time in the future** (rejected): the Event is real and only the clock is wrong.
- **Accept the key in the body with `text/plain`, which needs no preflight** (left for later): it adds a
  second way to authenticate and breaks no caller when it comes.

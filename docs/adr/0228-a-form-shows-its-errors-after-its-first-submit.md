---
status: accepted
build: [2405, 2406]
---

# A form shows its errors after its first submit

> Amends [[0205-a-console-form-is-a-tanstack-form-and-its-save-blocks]] (its schema run on blur, a
> field never edited skipping blur validation, a pointer press on Submit leaving validation to the
> submit, and an Automation panel revalidating on change after Save).

## Context

ADR 0205 runs a form's schema when a changed field loses focus. An error that appears under a field
can move Save while the mouse is still down on it, so the press lands elsewhere
([#2284](https://github.com/getsphericon/sphericon/issues/2284)). To avoid that, the console skips
blur validation for a field never edited and for a blur onto a pressed submit button of the same
form, which it detects from the DOM. Errors the skipped blurs did not compute are then stale, so the
submit revalidates first; the sign-up survey sets a field's blur state by hand to show its errors;
and an Automation panel already uses a different mode, TanStack Form's revalidation on change after
Save, so that a correction cannot move the next canvas control under a press.

Server refusals are written into each field's submit slot by the console and cleared by hand before
the next submit, because a Broadcast's Send and its review are writes of the form that are not its
submit.

## Decisions

- **One validation mode for every form: quiet until the first submit, then checked on each
  change.** It is TanStack Form's revalidation logic, set once in `useAppForm`; no form, field or
  page sets a timing of its own. Nothing appears under a field while the person is filling the form
  in, so no error can move a button under a press, and after a submit a correction clears its error
  as it is typed. The per-field blur heuristics, the revalidation before submit and the survey's
  hand-set blur state go.
- **Submit checks every field and shows all errors**, including those in untouched fields, as ADR
  0205 says.
- **Every write of a form is its submit.** Save, a Broadcast's Send and its review submit the same
  form, naming the action in the submit's meta. A refusal from the server is the form's async submit
  error, returned as field errors at the paths the server wrote, or the nearest field above one the
  form does not render. The library holds and clears them; the console writes no field meta by hand.
  A refusal still shows as soon as it arrives.

## Consequences

- A person who leaves a field with a mistake before the first submit sees nothing until they press
  Save.
- An Automation panel and every other form behave alike.
- The UI standards ("Forms and validation") and the frontend architecture doc ("Forms") describe the
  new timing and refusals when the tickets that build this ADR land.

## Considered options

- **Keep blur validation with the heuristics** (ADR 0205): rejected, it guesses a press from the DOM,
  leaves stale errors that the submit has to repair, and runs alongside a second mode.
- **Keep blur validation and reserve the space under each field** so an error moves nothing:
  rejected, it changes every form's layout to keep a timing the library does not need, and leaves a
  gap under every field.
- **Keep server refusals outside the form's submit**: rejected, it is the reason the console writes
  and clears field meta by hand; Send and review fit the submit once they name their action.

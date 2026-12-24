---
status: accepted
build: done
---

# A modal form with unsaved edits asks before it closes

Amends [[0348-every-add-has-an-address-and-a-search-param-never-picks-the-screen]]: the close button,
Escape and Cancel no longer drop a modal form's edits without asking.

## Context

A page with a form asks before the person leaves it with edits (a link, Back, a closed tab), and a
modal form asked on those alone: closing the modal dropped what was typed. Cloudscape
([unsaved changes](https://cloudscape.design/patterns/general/unsaved-changes/)) asks after any action
that loses data, whatever its size, and never when nothing changed. The UI standards departed from it
with no reason given, which [[0252-the-libraries-defaults-win-over-cloudscape]] does
not allow.

## Decision

Cancel, the close button, Escape and a click outside ask "Leave without saving?" (Keep editing, Leave)
while a form of the modal is not at its defaults and its write is not pending. An untouched form, or
one typed back to its defaults, closes at once, and so does a modal its own write closes. It is one
behavior for every modal form, a single field included, whether the modal has a path or is held in
component state.

It is Mantine's close guard (`useModalCloseGuard`): `SaveForm` sets it on the modal around it, so no
form and no modal declares anything, and a Cancel closes through it. A write closes its modal by
setting `opened`, which asks no guard. The app's modals share one `Modal.Stack`, so that Escape
reaches the top one alone: the question, and not the form under it.

A form whose answer shows in the same modal (a lookup, a test send, a preview) saves nothing, says
so, and closes at once.

## Considered

- **The router's blocker for every close.** It sees only a navigation, so a modal held in component
  state would still drop its edits, and each such modal would need a second mechanism.
- **A modal of our own around Mantine's that collects the forms' state.** Mantine has the guard
  (ADR 0252).

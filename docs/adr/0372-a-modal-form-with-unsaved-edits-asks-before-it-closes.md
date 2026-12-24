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

A modal that may hold a form is a `FormModal` in place of Mantine's `Modal`, a modal that opens one
over itself included. `SaveForm` tells the `FormModal` around it that it holds edits, so no form
declares it.

A form whose answer shows in the same modal (a lookup, a test send, a preview) saves nothing: it stays
in a plain `Modal` and closes at once.

## Considered

- **The router's blocker for every close.** It sees only a navigation, so a modal held in component
  state would still drop its edits, and each such modal would need a second mechanism.
- **A question of each form's own.** Every new form would have to remember it.

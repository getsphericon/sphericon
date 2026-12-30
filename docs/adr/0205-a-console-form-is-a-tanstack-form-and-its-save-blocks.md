---
build: [2405, 2406]
---

# A console form is a TanStack form, and its save blocks

The console's forms ran on `@mantine/form` under an engine of our own, with an editor session (an xstate machine) that kept
three contents, a base revision, the edits made during a Save and a notice of a changed resource. A page could not be read
without the engine, and validation timing and focus were written by hand.

## Decisions

- **Forms are `@tanstack/react-form`**, with the Mantine inputs bound once by `createFormHook`.
- **No engine.** A page writes its query, its form, its mutation and its buttons in the open. A shared piece is a component
  or a plain function, never a hook that loads, saves and navigates.
- **A save blocks.** The form is disabled while its write is pending. After it succeeds the form is reset to the resource the
  server answered, which makes it clean for the leave warning and shows what the server normalized.
- **The last write wins on the console's API.** The server compares no revision an ordinary Save carries. `/api` and MCP
  keep the check of ADR 0119, and an operation over what a review showed (Send, Schedule, Publish) still names the
  revision the review approved. A Contact's Custom fields, often written by a machine, are sent as changes by key
  (ADR 0415).
- **One validation mode for every form: quiet until the first submit, then checked on each change.** It is TanStack Form's
  revalidation logic, set once in `useAppForm`; no form, field or page sets a timing of its own. Submit checks every field
  and shows all errors, untouched fields included.
- **Every write of a form is its submit.** Save, a Broadcast's Send and its review submit the same form and name the action
  in the submit's meta. A refusal from the server is the form's async submit error, at the paths the server wrote, so the
  library holds and clears it.

## Considered options

- **Keep `@mantine/form` and remove only the engine.** Every page is rewritten either way, and TanStack Form documents what
  `@mantine/form` leaves to the page: async validators, linked fields, typed field names, server errors from submit.
- **Keep revisions and show a conflict.** The notice and the base revision were most of the editor session, and a console
  edited by one team at a time rarely meets a conflict. A script that overwrites a person unseen is another matter, hence
  `/api`.
- **Let edits continue during a save.** It is what made three contents necessary, and a save takes a moment.
- **Validate a field when it loses focus.** We did this and dropped it: an error that appears under a field can move Save while
  the mouse is down on it, so the press lands elsewhere
  ([#2284](https://github.com/getsphericon/sphericon/issues/2284)). Guessing the press from the DOM left stale errors.
- **Validate on blur and reserve the space under each field.** It changes every form's layout and leaves a gap under every
  field, to keep a timing the library does not need.

## Consequences

- A person who leaves a field with a mistake before the first submit sees nothing until they press Save.

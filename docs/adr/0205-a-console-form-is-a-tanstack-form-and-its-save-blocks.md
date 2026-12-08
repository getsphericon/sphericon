---
status: accepted
build: none
---

# A console form is a TanStack form, and its save blocks

> Amends [[0203-a-console-form-edits-the-site-resource-as-it-is]] (its update's `revision`, its
> validation on blur) and [[0119-an-edit-names-the-revision-it-was-made-on]] for `/site`: the server compares no
> revision a console write carries, and the last write wins. `/api` and MCP keep the ADR as it is, and so does the revision a
> review is computed on, which Send, Schedule and Publish name.

The console's forms run on `@mantine/form` under an engine of their own: `defineResource`,
`defineEditForm` and `defineModalEditor` build the pages, and an editor session (`src/editing/`, an
xstate machine) keeps three contents, a base revision, edits made during a Save, a changed-resource
notice and its two ways out. A page cannot be read without the engine, a form's validation timing
and focus are hand-written in `useSchemaForm`, and each conversion between the API and a form is a
layer of its own.

## Decisions

- **Forms are `@tanstack/react-form`**, with the Mantine inputs bound once by `createFormHook`. Its
  validation timing is the library's: the schema runs on change and a field shows its error once
  touched. A failed submit focuses nothing; the error shows under its field.

  One exception ([#2284](https://github.com/getsphericon/sphericon/issues/2284)): a field left
  without a change is not touched by its blur, whether a click or Tab took the focus away; the bound
  field hands the form its blur only once its value changed (`blurOf`, `src/forms/fieldState.ts`).
  The error that blur would show comes up while the mouse button that took the focus is still
  down, and when that press is on the submit button, the error can push the button from under it,
  so that no click fires. Telling a click from Tab would mean tracking pointer presses, which the
  form does not do, so both are treated alike. Such a field shows its error on the submit, which
  touches every field, or when a page checks it (`validateField`)
  ([Forms and validation](../standards/ui.md#forms-and-validation)).

- **No engine.** A page writes its query, its form, its mutation and its buttons in the open. A
  shared piece is a component or a plain function, never a hook that loads, saves and navigates.
- **A save blocks.** The form is disabled while its write is pending. After it succeeds the form
  is reset to the resource the server answered, which makes it clean for the leave warning and
  shows what the server normalized.
- **The last write wins on `/site`.** A console write may carry the revision of the read it edits,
  since its body is that read with its edits (ADR 0206, `@takesTheRead`), and the server ignores it;
  the row's revision still moves for `/api` and MCP. An operation over what a review showed
  (Send, Schedule, Publish) still names the revision the review approved.
- **An operation is a mutation** (Publish, Revert, Send now, Schedule): its button waits while the
  form is dirty or a write is pending.

## Consequences

- `src/resources/defineResource.tsx`, `resourceEditor.ts`, `src/editing/` with `ChangedNotice`,
  `src/resources/schemaForm.ts` and `@mantine/form` go, and `xstate` with `@xstate/react` leave the
  app (`packages/analytics` keeps its own). The Automation canvas saves the same way.
- `docs/standards/ui.md` loses "Editor sessions" and its validation-timing and focus rules.
- A `revision_changed` refusal no longer reaches the console; a write that fails otherwise is a toast
  and a read of the shown queries again (`src/queryClient.ts`).

## Considered options

- **Keep `@mantine/form` and remove only the engine.** Every page is rewritten either way; TanStack
  Form gives per-field validators with async debounce, linked fields, listeners, typed field names
  and server errors from submit as documented features, where `@mantine/form` leaves them to the
  page.
- **Keep revisions and show a conflict.** The notice, its two ways out and the base-revision
  bookkeeping are most of the editor session; a console edited by one team at a time rarely meets a
  conflict, and `/api` and MCP, where a script overwrites a person unseen, keep the check.
- **Let edits continue during a save.** It is what made three contents necessary; a save takes a
  moment, and a blocked form is simpler to reason about and to test.

---
status: accepted
build: none
---

# A console form is a TanStack form, and its save blocks

> Amends [[0203-a-console-form-edits-the-site-resource-as-it-is]] (its update's `revision`, its
> validation on blur) and [[0119-an-edit-names-the-revision-it-was-made-on]] for `/site`: the server compares no
> revision a console write carries, and the last write wins. `/api` and MCP keep the ADR as it is, and so does the revision a
> review is computed on, which Send, Schedule and Publish name.

> **Amended by [[0415-the-console-edits-a-contacts-custom-fields-as-changes]]:** a Contact's update
> carries only the Custom fields a Member changed, by key.

The console's forms run on `@mantine/form` under an engine of their own: `defineResource`,
`defineEditForm` and `defineModalEditor` build the pages, and an editor session (`src/editing/`, an
xstate machine) keeps three contents, a base revision, edits made during a Save, a changed-resource
notice and its two ways out. A page cannot be read without the engine, a form's validation timing
and focus are hand-written in `useSchemaForm`, and each conversion between the API and a form is a
layer of its own.

## Decisions

- **Forms are `@tanstack/react-form`**, with the Mantine inputs bound once by `createFormHook`. Its
  schema runs through the library's `onBlur` validator. During first input a field stays quiet.
  Leaving a changed field shows its error. Submitting shows errors on all fields, including
  untouched ones. After Save, an Automation panel uses TanStack Form's default revalidation on
  change so correcting a field cannot move the next canvas control under a press. A refusal
  from the server shows as soon as it arrives.

  A field that was never edited skips blur validation. A pointer press on Submit also leaves
  validation to the submit itself, since inserting an error while the button is pressed can
  move it before the click lands ([#2284](https://github.com/getsphericon/sphericon/issues/2284)).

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

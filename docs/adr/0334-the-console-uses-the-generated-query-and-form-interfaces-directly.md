---
build: [3414, 3418, 3419, 3420, 3421, 3422, 3423, 3424, 3425, 3426]
---

# The console uses the generated query and form interfaces directly

> Builds on [[0333-orval-generates-the-console-client]],
> [[0205-a-console-form-is-a-tanstack-form-and-its-save-blocks]].

A generic mutation hook currently coordinates cache updates, field errors, notifications and
navigation. A single save can put the same refusal through two handlers. Give each concern
one owner so that a page can show what it reads and what a button does.

## Read and refresh

The route validates its search and preloads the generated query through TanStack Router and
Query. The page uses the same generated options and parameters. Keep page, search and filter
values aligned with the API. Omit defaults consistently across callers so equivalent queries
use one key. A generated hook can read directly in a component. A loader or a table that accepts
options can use the generated options without a second registry of list queries.

Keep the toolbar and current list visible together during navigation. A failed initial load
uses the error boundary with retry. A failed refresh leaves the rows visible with an alert.
Retain presentation components such as PagedTable where they provide this behavior.

Use generated mutation hooks directly. The QueryClient owns invalidation. After a successful
write invalidate all queries, and after a refusal refresh queries that already hold data.
Await the refresh before completing the action. This costs some extra reads and avoids
maintaining a dependency graph on every page. Handle session expiry and access challenges
centrally.

For an imperative POST marked `@effect("read")`, Orval's mutation options set
`meta.invalidates` to false for both outcomes. A screen can still opt out explicitly when
it owns the refresh, for example when ending a session.

## Submit and report the outcome

Use TanStack Form's `createFormHook` with Mantine controls. Validate with the generated Zod
schema for the submitted operation. Stay quiet until submit, then revalidate on change.
Block editing during a save. Retain shared rendering, accessibility and unsaved-change
behavior. Do not add a generic CRUD or mutation layer to coordinate them.

The async submit validator awaits the write. On a field refusal it can return the site body
from `error.info` directly under [[0332-the-site-contract-follows-the-task]]. TanStack Form
owns the errors and clears them as the user corrects the values. Show a nested refusal at
the nearest rendered field if its own control is absent. An unknown path alone can fail a
submit invisibly. Surface any message that has no visible field or form placement in an error
toast. An action outside a form also uses an error toast. Never show the same error twice.

Use a success toast only when the interface would otherwise leave the outcome unclear.
For Topics, close the dialog on successful create or rename, preserving page and filters even
when the result falls outside them. Archive and restore refresh the visible list. None of
these four actions needs a success toast. A duplicate name keeps the dialog open and shows
the error on Name. A refused restore keeps the row and shows the reason.

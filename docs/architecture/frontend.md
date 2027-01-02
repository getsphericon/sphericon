# Frontend

[Architecture](../architecture.md) → Frontend

How the frontend is built: its routes, layers, forms and data. How a screen behaves (delete
confirmations, form validation, tables, empty states, loading, errors, wording) is
[UI standards](../standards/ui.md); how to work in `src/` (tests, i18n, lint) is `src/AGENTS.md`.

## An Edition's screens

The core's frontend has no screen of an Edition and names none (ADR 0393). `src/edition/`
is the seam: the core reads three modules through the import path `#edition/`, and a build of an
Edition puts a directory of its own, outside this tree, in their place:

- `routeTree.gen.ts`: the generated route tree. The Edition's holds the core's routes and its own,
  mounted by TanStack Router's virtual file routes; a route file there sits at
  the path it would have in `src/routes/` and joins the layouts there.
- `console.ts`: the section it adds to the Staff console (`src/console/section.ts`), when it is offered
  and its menu entry.
- `catalogs.ts`: its texts, a namespace beside the core's.

An Edition builds its frontend with `appConfig` of `vite.config.ts`, given its directory and routes. It is a
TypeScript program of its own, since the two route trees declare the same types. It imports the core as
`#core/…` (an alias of `appConfig`, and a `paths` entry of its own tsconfig), resolves the packages from the core's `node_modules`, and its tests are the `edition` project of
Vitest, which exists only when `appConfig` is given an Edition.

## Routes

Routing is TanStack Router **file-based**: `src/routes/` holds only thin route files. `foo.tsx` has
the guards and search schemas and never imports a page; the page component is bound in the sibling
`foo.lazy.tsx` (`createLazyFileRoute`). That keeps `import/no-cycle` clean (a page imports its
route's `Route`, the route never imports the page) and lets Fast Refresh update a page instead of
reloading the tab. The pages themselves live in `src/pages/`, and `src/router.ts` builds the router
with the `QueryClient` in its context. A page reaches its route (`to`, `useParams`, `useSearch`)
through the route file's `Route` export; never rebuild the tree by hand. Route guards read the
workspaces list through `requireWorkspaces` (`src/guards.ts`, the shared query cache) and redirect
to `/sign-in` on 401.

**Every page's route sets the browser title in its own `head`**, after its `loader` (TanStack Router
infers the options in order): `head: (context) => pageHead(context, title)`, or
`workspacePageHead` on a page of a Workspace, which adds the Workspace's name (`src/utils/pageHead.ts`).
The router shows the deepest route's title; a route without one shows the product's name alone.

**A search param never decides which screen or record is open** (ADR 0348): it filters, searches,
orders or pages the screen, or carries a one-time value from outside (a mailed token). A dialog that an
Add opens is a child route ending in `/new`, drawn in the list's `<Outlet />`; a tab with an address is
a path.

**An unknown address is answered by the route of a menu**, never by the page under it. The routes
that own one set `notFoundComponent: NotFoundPage`: a Workspace, its settings, an Organization and the
Staff console's signed-in part. The router gives an unmatched address to the nearest route that sets
it, so the not-found page takes the page's place and the menu stays. Without one it takes the nearest
route with child routes, which for a list with dialogs is the list itself, and its `<Outlet />` draws
the not-found page under the list. So a list needs nothing of its own; a new shell with such a list
under it sets the option on its route.

**A routed dialog** is `RoutedDialog` (`src/components/`): a Mantine `Modal`, always opened, that
closes to its list through `useCloseDialog` and shows `MissingPermission` in place of the body without
the Add's Permission. The list is the parent route (`settings/domains.tsx`); where sibling pages share
its path they are un-nested with a `_` suffix (`data-sources_/`), so the list does not wrap them.

- Its Add is a link (`AddButtonLink`, and `EmptyAddLink` in the empty state) that passes `search`, so
  the list's search and page stay. Both keep the scroll of the page under the dialog; an
  `AddButtonLink` to a create page passes `resetScroll`.
- Its form has a `LeaveGuard`. A dialog that reads data for its body has a `QueryBoundary` inside.
- What a write does next (close, navigate, redirect) is a callback of the call
  (`mutateAsync(variables, { onSuccess })`), which TanStack Query does not run once the dialog is
  gone, so a late success never pulls the person off another page. The toast stays on the hook. A
  create that opens its editor stays pending once it succeeds (`isPending || isSuccess`).
- A page whose write leads elsewhere (a create page, the deletion of the record shown) navigates from
  the hook and asks `useStillHere` first: the component that wrote, a menu's item for one, may be gone
  while the person is still there. A write that ends their access (leaving a Workspace, a sign-out)
  navigates without asking.
- A dialog that shows a secret or a link once refuses closing while its write is pending (`pending`).
- What the list shows of the dialog's result (the DNS records of a new domain, an invitation's link)
  goes through a context of Mantine's `createSafeContext`: the list provides what shows the result,
  and a dialog mounted without its list throws rather than losing it.
- A dialog of an existing record with an address (`integrations/$providerId/inputs/$inputId`) is a
  child route of its page too. Its rows are links, an id the page does not have says so inside the
  dialog, and `returnFocus` gives the focus back to the row on close.
- The dialog of a new Topic is the rename's `TopicModal` at an address, and the dialog of a new sender
  closes to its account's page with an access check of its own: both are a `Modal` of their own.

**A search param at its default stays out of the URL**, so a page opened plainly keeps a bare URL
and a param in it is always a pick. The schema carries the default (`.default(value).catch(value)`:
absent and unreadable alike read as it), and the route strips it from every link and navigation
with the router's `stripSearchParams` (`search: { middlewares: [stripSearchParams(DEFAULTS)] }`,
`PAGED_DEFAULTS` in `src/searchSchemas.ts`). A page reads the param as it is and a navigation sets
the value it means, the default included.

## Layers

Layers are checked by easement (`easement.yml`, `mise run check:arch`): `src/components`, `forms`,
`hooks`, `layouts` and `utils` never import a page; a page never imports a `*.lazy.tsx`; only
`*.lazy.tsx` route files import a page; a feature directory under `src/pages` never imports another
feature's (what two features share, such as the Condition builder, lives in `src/components`);
`src/generated` imports only generated code. Something a route's search schema needs lives in
`src/utils`, not next to its page. Every file under `src/` must belong to a component (`strict`),
so a new top-level directory is added to `easement.yml`.

**A Broadcast's pages are copied per Channel, on purpose.** Each Channel's edit and report pages,
form, Test send and preview are its own (ADR 0210), and Channels will differ more as they are
added, so the frontend builds no abstraction over them: a copy between two Channels' pages is not a
duplicate to remove. Only the parts every Channel shares take props and name no Channel. This holds
for now and is revisited once more Channels exist.

## Forms

The Site Topics tag is the Orval reference. Use each generated write schema and mutation together
and pass the form values to the operation. Topic create and rename each accept a name. They have
separate request models so either operation can evolve independently. The table reads a projection
with report links, and the selector reads paged ID, name and archive state. A saved Topic is looked
up by ID to preserve its label and eligibility when the list changes.

A frontend form is `@tanstack/react-form` through `src/forms` (ADR 0205): `useAppForm` binds the
Mantine inputs once (`createFormHook`), `SaveForm` submits the form and disables it while its write
is pending. A write of a form is its submit: the form's async submit validator makes it
(`refusedBy`), and a refusal comes back as field errors the library holds, under the fields they name. Every form has one validation mode, set once
in `useAppForm`: quiet until the first submit, then checked on each change; the schema is
the form's `onDynamic` validator, and no form or field sets a timing of its own. No layer converts between the API and a form (ADR 0206). Use the generated write schema and
initialize the editable values from the read or from the create defaults. The server trims text,
fills its defaults and names refused fields as the form does (`entries[1].name`).
Only a widget keeps a shape of its own: the Condition builder's tree, the Automation canvas's flow,
a `NumberInput`'s blank as `null`. After a Save the form closes or resets to the saved values, according to the workflow. A page writes its form in the open, as [UI standards](../standards/ui.md) ("Forms and
validation", "Editors") says. A manifest's JSON Schema is drawn by react-jsonschema-form as
one part of the form (ADR 0307): `field.AuthorizationField` for the access to an account, whose value holds `values` and
`secrets`; `field.SettingsField` where `secrets` is a field beside the `values` (a sender, an Inbound adapter, direct
callbacks); `field.SchemaField` for the parameters of an operation, which have no secret. A form a person can leave half-typed renders `<form.AppForm><form.LeaveGuard …/></form.AppForm>`, the form's `LeaveDialog` (`pending` is its write in flight). A `SaveForm` in a modal asks before closing drops its edits ([UI standards](../standards/ui.md), "Unsaved changes").

## Data

**The frontend keeps as little state of its own as it can.** The server and the query cache hold the
data; a value derived from them is computed where it is shown, not copied into component state and
kept in sync. What the screen needs and the contract does not give is changed in the contract
(`/ui` is the frontend's own), not worked around in the page.

Load states: a component reads its data with `useSuspenseQuery` under a `QueryBoundary`
(`src/components/QueryBoundary.tsx`), which shows the skeleton, the error and a retry. A plain
`useQuery` is for a query behind `enabled`, a permission probe and `PagedTable`'s list, whose grid
keeps its toolbar on screen and shows its own skeleton while the list loads. A detail route loads
its record with `preload` (`src/utils/preload.ts`).

Nothing tracks what a write changed: the `QueryClient` (`src/queryClient.ts`) invalidates every
query after each mutation, and every query that holds data after a refused one (`rereadShown`),
before the mutation's own `onSuccess` or `onError`, so a refusal needs no reread of its own (the
next attempt is made on what is stored), and a read stays fresh for 30 seconds otherwise, guards
included. A mutation never lists keys to invalidate and sets no cache by hand. Mark a POST that
changes no state with `@effect("read")` in TypeSpec. When a click runs that read, Orval supplies
`meta: { invalidates: false }`. For data observed by a screen, add the read to `observedReads`
in `orval-browser.ts`. The generated query includes its body in the key and disables retry.
Keep explicit opt-outs for actions that manage their own refresh. For a composite read like
the Contact merge preview, spread the generated mutation options into `useMutation` and give
it the composite `mutationFn` last. With an options transformer, Orval supplies its generated
function after the hook's arguments.

## Lists

A list pages by number (ADR 0342): every list of the frontend is a `PagedTable` preloaded by its
route, with the total the contract answers. The one exception is the `/ui-staff` job list, which River
returns only by cursor and which is a `CursorTable`. The frontend has this one model and nothing
else keeps previous data for a list. A screen that needs another way to page, filter or order
changes the `/ui` contract, not the frontend.

A paged list loads in its route's `loader`: `loaderDeps` is the route's search and the loader
preloads the same generated query that the page hands to `PagedTable`. List parameter helpers in
`src/utils/listParams.ts` omit defaults consistently. The Topics route normalizes its search through
`topicListParams`. The loader and table use these parameters with the same generated query
options. A
new page, view or filter is a navigation, and the router keeps the page on screen, rows or empty
state, until the next list is in. A query that local state changes (a report's period) changes in
`startTransition`. No `keepPreviousData` and no deferred copies: the old data under the new props
describes another list (the archived filter's empty rows under the kept list's add button).

A paged list's page is its route's `page` search param: the route validates `pagedSearch`, or
`archivableSearch` for a list with an Archived chip (`src/searchSchemas.ts`). The page hands
`PagedTable` its list query and a `withPage` navigation.

The job list is `CursorTable` (`src/components/CursorTable.tsx`): the generated suspense
infinite options of the list (`cursorTable` in `orval.config.ts`, for `StaffJobs_list` only), read from the empty cursor, the
pages' rows one after another and Load more beneath them. It names no list; the screen gives it the columns, the
empty state and the toolbar filter, and a QueryBoundary holds the first page. A filter that is
local state changes the options in `startTransition`; one in the route's search is a navigation,
which the router does in a transition, so the rows shown stay until the filtered ones are in.

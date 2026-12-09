# Frontend architecture

- The README mentions oRPC, but the site client is
  actually the generated `@hey-api/openapi-ts` fetch client + react-query hooks in
  `src/generated/site/` (consume these, don't hand-write fetch calls).
- Routing is TanStack Router **file-based**: `src/routes/` holds only thin route files. `foo.tsx` has the
  guards and search schemas and never imports a page; the page component is bound in the sibling
  `foo.lazy.tsx` (`createLazyFileRoute`). That keeps `import/no-cycle` clean (a page imports its
  route's `Route`, the route never imports the page) and lets Fast Refresh update a page instead of
  reloading the tab. The pages themselves live in
  `src/pages/`, and `src/router.ts` builds the router with the `QueryClient` in its context. A page
  reaches its route (`to`, `useParams`, `useSearch`) through the route file's `Route` export; never
  rebuild the tree by hand. Route guards read the workspaces list through `requireWorkspaces`
  (`src/guards.ts`, the shared query cache) and redirect to `/login` on 401. Tests mount a page with
  `renderWithRouter(ui, routeMount(Route, params))`, which mirrors the route's ancestry.
- Layers are checked by easement (`easement.yml`, `mise run check:arch`): `src/components`, `forms`,
  `hooks`, `layouts` and `utils` never import a page; a page never imports a `*.lazy.tsx`;
  only `*.lazy.tsx` route files import a page; a feature directory under `src/pages` never imports
  another feature's (what two features share, such as the Condition builder, lives in
  `src/components`); `src/generated` imports nothing of ours. Something a route's search schema
  needs lives in `src/utils`, not next to its page. Every file under `src/` must belong to a
  component (`strict`), so a new top-level directory is added to `easement.yml`.
- How a screen behaves (delete confirmations, form validation, tables, empty states, loading,
  error messages, wording) is `docs/standards/ui.md`, after Cloudscape (ADR 0091); read it before
  you add or change a screen, and look a component up through the Mantine MCP before you write one.
- A form is `@tanstack/react-form` through `src/forms` (`useAppForm`, the bound Mantine fields,
  `SaveForm`, `showFieldErrors`; ADR 0205), written in the open on its page as `docs/standards/ui.md`
  ("Forms and validation", "Editors") says.
- A library comes before a hand-written helper: `@mantine/hooks` and `ahooks` for hooks, `es-toolkit`
  for utilities, `@mantine/charts` for charts, dates through `src/utils/datetime.ts` (dayjs, which
  `easement.yml` refuses elsewhere; feeds show `<RelativeTime>`).
- Load states: a component reads its data with `useSuspenseQuery` under a `QueryBoundary`
  (`src/components/QueryBoundary.tsx`), which shows the skeleton, the error and a retry. A plain
  `useQuery` is for a query behind `enabled`, a permission probe and `PagedTable`'s list, whose
  grid keeps its toolbar on screen and shows its own skeleton while the list loads. A detail route loads its
  record with `preload` (`src/utils/preload.ts`).
- Nothing tracks what a write changed: the `QueryClient` (`src/queryClient.ts`) invalidates every
  query after each mutation, and every query that holds data after a refused one (`rereadShown`),
  before the mutation's own `onSuccess` or `onError`, so a refusal needs no reread of its own (the
  next attempt is made on what is stored), and a read stays
  fresh for 30 seconds otherwise, guards included. A mutation never lists keys to invalidate and
  sets no cache by hand; one that stores nothing (a dry run, a preview, an
  export, a read a click makes before a move, such as a review before its confirmation) sets
  `meta: { invalidates: false }` (`invalidate: false` in `useResourceMutation`).
- A paged list loads in its route's `loader`: `loaderDeps` is the route's search and the loader
  `preload`s the list query of it (`src/utils/listQueries.ts`), which the page hands `PagedTable`.
  A new page, view or filter is a navigation, and the router keeps the page on screen, rows or empty
  state, until the next list is in. A query that local state changes (a report's period) changes in
  `startTransition`. No `keepPreviousData` and no deferred copies: the old data under the new props
  describes another list (the archived filter's empty rows under the kept list's add button).
- A paged list's page is its route's `page` search param: the route validates `pagedSearch`, or
  `archivableSearch` for a list with an Archived chip (`src/searchSchemas.ts`). The page hands
  `PagedTable` its list query and a `withPage` navigation. A form a person can leave half-typed
  renders `LeaveDialog`.
- **A search param at its default stays out of the URL**, so a page opened plainly keeps a bare URL
  and a param in it is always a pick. The schema carries the default (`.default(value).catch(value)`:
  absent and unreadable alike read as it), and the route strips it from every link and navigation
  with the router's `stripSearchParams` (`search: { middlewares: [stripSearchParams(DEFAULTS)] }`,
  `PAGED_DEFAULTS` in `src/searchSchemas.ts`). A page reads the param as it is and a navigation sets
  the value it means, the default included.
- A dependency a test can reach is listed in `optimizeDeps.include` (`vite.config.ts`), a tracker
  one as `@sphericon/analytics > <pkg>`: found mid-run, Vite reloads the browser and fails tests.
- Toasts go through `useNotify()` (`src/hooks/useNotify.ts`), never Mantine's global `notifications`
  (lint refuses it): a `NotificationsProvider` owns one store per mount, and `renderWithProviders`
  mounts its own, so no test needs to clean toasts up. In tests the browser prefers reduced motion,
  which the theme respects, so no transition runs; portals stay on and render into the test's own
  container (`renderWithProviders`), so a menu in a data grid's cell, which the grid clips, opens
  over the page and the screen's locators find it.
- i18n via i18next; `locales/en/translation.json` at the repository root, types generated by `mise run generate:i18n-types`. The app runs on
  its own instance (`src/i18n.ts`), reached through `useTranslation`; the global `i18next` is never
  initialised and holds no string (`easement.yml` refuses it).
  **English is the only locale.** There are no `ru`/`es` (or any other) catalogs, in `locales/` or in
  `internal/kernel/i18n/locales/`: a new string gets its `en` entry and nothing else, and no Russian or other
  non-English text goes into the repo. A key no code reads fails `check:i18n` and `mise run fix`
  deletes it; a key looked up by a value from the API (`$.rules.firingStatus[status]`) is invisible
  to the extractor, so its family goes into `preservePatterns` in `i18next.config.ts`.
- Lint is **oxlint** (all plugins, type-aware via oxlint-tsgolint, and TanStack's Query and Router
  ESLint plugins through `jsPlugins`; `oxlint.config.ts`) and format is **oxfmt** (`oxfmt.config.ts`; also formats Markdown/YAML/JSON). Single quotes, no semicolons, generated dirs ignored. A finding is fixed, not silenced; one line opts out only with a reason (`CODING_STANDARDS.md`, "Project checks").
- Unused deps/files/exports are caught by **knip** (`knip.ts`); secrets by **betterleaks** (`.betterleaks.toml`); workflows by **jactionlint** + **zizmor**; Go vulns by **govulncheck** (`mise run check:vulns`, nightly).
  Type-check is **tsc** (TypeScript 7, the native compiler).

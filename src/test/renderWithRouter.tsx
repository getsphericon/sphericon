import {
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
  Outlet,
  RouterProvider,
} from '@tanstack/react-router'
import type { AnyRoute, RouterHistory } from '@tanstack/react-router'
import { http } from 'msw'
import type { ReactElement } from 'react'

import { getSiteInstanceGetReleaseMockHandler } from '../generated/site-orval/site-instance/site-instance.msw.ts'
import { getSiteOrganizationAuditListUrl } from '../generated/site-orval/site-organization-audit/site-organization-audit.ts'
import { getSiteOrganizationsListHoldsMockHandler } from '../generated/site-orval/site-organizations/site-organizations.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { createAppRouter } from '../router.ts'
import { workspace } from './payloads.ts'
import { makeQueryClient, renderWithProviders } from './renderWithProviders.tsx'
import { siteRefusal } from './siteRefusal.ts'

interface PageMount {
  route: AnyRoute
  ui: ReactElement
}

interface RenderWithRouterOptions {
  destinations?: PageMount[]
  // Memory-history entry the router starts on. The default carries a `workspaceId`
  // param so components calling useParams({ strict: false }) see one, matching
  // the app's workspace-scoped routes.
  initialPath?: string
  // A history of the browser's kind in place of the one in memory, whose Back asks no blocker: it
  // starts where it is, not on `initialPath`.
  history?: RouterHistory
  // The real route the component is the page of (from routeMount): the test router mirrors
  // its ancestry, so route ids, `route.useParams()` and `useParams({ from })` resolve as in
  // the app. Without it the component is mounted flat under `/workspaces/$workspaceId`.
  route?: AnyRoute
}

// Bare routes with the same ids and search schemas as `route` and each of its ancestors,
// rendering `ui` at the leaf. Guards and layouts are the app's business, not the page's.
function mirroredTree(pages: PageMount[]) {
  const root = createRootRoute()
  const mirrors = new Map<string, AnyRoute>()
  const children = new Map<AnyRoute, AnyRoute[]>()
  const screens = new Map(pages.map(({ route, ui }) => [route.id, ui]))
  function mirror(route: AnyRoute): AnyRoute {
    if (route.isRoot) {
      return root
    }
    const known = mirrors.get(route.id)
    if (known) {
      return known
    }
    const options = route.options
    const parent = mirror(options.getParentRoute())
    const getParentRoute = () => parent
    const ui = screens.get(route.id)
    const component = ui ? () => ui : Outlet
    // The route's own search schema, its search middlewares and its static data too: the page reads
    // its search and builds its URLs as the app does, and a layout reads what the route declares.
    const { validateSearch, search = {}, staticData = {} } = options
    const copy =
      'path' in options
        ? createRoute({
            getParentRoute,
            path: options.path,
            component,
            validateSearch,
            search,
            staticData,
          })
        : createRoute({
            getParentRoute,
            id: options.id,
            component,
            validateSearch,
            search,
            staticData,
          })
    // A file route that opts out of a parent layout has a distinct id and URL path.
    if ('path' in options && 'id' in options) {
      Object.assign(copy.options, { id: options.id })
    }
    mirrors.set(route.id, copy)
    const siblings = children.get(parent) ?? []
    siblings.push(copy)
    children.set(parent, siblings)
    return copy
  }
  for (const page of pages) {
    mirror(page.route)
  }
  for (const [parent, routes] of children) {
    parent.addChildren(routes)
  }
  return root
}

function flatTree(ui: ReactElement) {
  const root = createRootRoute()
  return root.addChildren([
    createRoute({
      getParentRoute: () => root,
      path: '/workspaces/$workspaceId',
      component: () => ui,
    }),
  ])
}

// renderWithRouter mounts `ui` inside a minimal in-memory TanStack router so components that call
// useNavigate/useParams render without the real route tree. Navigation happens: a test reads where
// the page sent the person in `router.state.location` (its pathname and parsed search). A target
// outside the mirrored tree renders nothing, and its location is still the target.
export async function renderWithRouter(
  ui: ReactElement,
  {
    initialPath = '/workspaces/101',
    history = createMemoryHistory({ initialEntries: [initialPath] }),
    route,
    destinations = [],
  }: RenderWithRouterOptions = {},
) {
  const router = createRouter({
    routeTree: route ? mirroredTree([{ route, ui }, ...destinations]) : flatTree(ui),
    history,
    // The page a navigation leaves for is not in the test's tree: nothing renders there.
    defaultNotFoundComponent: () => null,
  })
  const queryClient = makeQueryClient()
  const screen = await renderWithProviders(<RouterProvider router={router} />, queryClient)
  return { screen, router, queryClient }
}

// renderApp mounts the real route tree, guards and pages on a fresh QueryClient. Passing an
// existing history starts a fresh app at the current entry, as a browser refresh does.
export async function renderApp(entry: string | RouterHistory) {
  const queryClient = makeQueryClient()
  const history =
    typeof entry === 'string' ? createMemoryHistory({ initialEntries: [entry] }) : entry
  const router = createAppRouter(queryClient, history)
  const screen = await renderWithProviders(<RouterProvider router={router} />, queryClient)
  return { screen, router }
}

// What the app around a workspace page reads under renderApp: the Workspaces the guard checks (the
// default one, 101) and the release the shell shows.
export function appShell() {
  return [
    getSiteWorkspacesListMockHandler([workspace()]),
    getSiteInstanceGetReleaseMockHandler({}),
    getSiteOrganizationsListHoldsMockHandler([]),
    // The probe of the Organization audit log an Owner's sidebar asks: refused, so no link.
    http.get(getSiteOrganizationAuditListUrl(':organizationId'), () => siteRefusal(402)),
  ]
}

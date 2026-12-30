import type { QueryClient } from '@tanstack/react-query'
import { createRouter } from '@tanstack/react-router'
import type { RouterHistory } from '@tanstack/react-router'

import { routeTree } from '#edition/routeTree.gen.ts'

import { AppErrorPage } from './components/AppErrorPage.tsx'
import { NotFoundPage } from './components/NotFoundPage.tsx'
import { onStaffSessionEnded } from './queryClient.ts'

// The router of the app over `history`: the browser's in the app, one in memory in a test.
export function createAppRouter(queryClient: QueryClient, history: RouterHistory) {
  const router = createRouter({
    routeTree,
    history,
    context: { queryClient },
    defaultNotFoundComponent: NotFoundPage,
    defaultErrorComponent: AppErrorPage,
    defaultPreload: 'intent',
    defaultPreloadStaleTime: 0,
  })
  onStaffSessionEnded(queryClient, async () => router.invalidate())
  return router
}

export type AppRouter = ReturnType<typeof createAppRouter>

declare module '@tanstack/react-router' {
  interface HistoryState {
    // The address of the link that takes the focus after this navigation (AppRoot).
    returnFocusTo?: string
  }

  interface StaticDataRouteOption {
    providesMain?: boolean
    // The page is one a recipient opens, so it is in the browser's language (ADR 0381).
    recipient?: boolean
    // The route and the pages under it render under the settings sidebar (WorkspaceLayout).
    settingsSidebar?: boolean
  }

  interface Register {
    router: AppRouter
  }
}

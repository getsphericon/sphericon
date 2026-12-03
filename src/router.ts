import type { QueryClient } from '@tanstack/react-query'
import { createRouter } from '@tanstack/react-router'
import type { RouterHistory } from '@tanstack/react-router'

import { AppErrorPage } from './components/AppErrorPage.tsx'
import { NotFoundPage } from './components/NotFoundPage.tsx'
import { routeTree } from './routeTree.gen.ts'

// The router of the app over `history`: the browser's in the app, one in memory in a test.
export function createAppRouter(queryClient: QueryClient, history: RouterHistory) {
  return createRouter({
    routeTree,
    history,
    context: { queryClient },
    defaultNotFoundComponent: NotFoundPage,
    defaultErrorComponent: AppErrorPage,
    defaultPreload: 'intent',
    defaultPreloadStaleTime: 0,
  })
}

export type AppRouter = ReturnType<typeof createAppRouter>

declare module '@tanstack/react-router' {
  interface StaticDataRouteOption {
    providesMain?: boolean
    // The route and the pages under it render under the settings sidebar (WorkspaceLayout).
    settingsSidebar?: boolean
  }

  interface Register {
    router: AppRouter
  }
}

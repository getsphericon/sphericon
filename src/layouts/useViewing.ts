import { useMatchRoute } from '@tanstack/react-router'

import type { WorkspaceNavPage } from './WorkspaceNavLink.tsx'

// Whether one of the entry's pages, or anything under it, is on screen.
export function useViewing(workspaceId: string): (page: WorkspaceNavPage) => boolean {
  const matchRoute = useMatchRoute()
  return ({ route, tabs }) =>
    [{ route }, ...(tabs ?? [])].some((tab) =>
      Boolean(matchRoute({ to: tab.route.to, params: { workspaceId }, fuzzy: true })),
    )
}

import { createFileRoute, redirect } from '@tanstack/react-router'

import { siteWorkspacesListOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import { requireWorkspaces } from '../../../guards.ts'
import { pageHead } from '../../../utils/pageHead.ts'
import { Route as newWorkspaceRoute } from '../new.tsx'
import { Route as overviewRoute } from './index.tsx'

export const Route = createFileRoute('/workspaces/$workspaceId')({
  staticData: { providesMain: true },
  // Authenticates and verifies the Workspace id is one the user belongs to.
  beforeLoad: async ({ context, params, location }) => {
    const workspaces = await requireWorkspaces(context.queryClient, location.href)
    if (!workspaces.some((w) => w.id === params.workspaceId)) {
      const [fallback] = workspaces
      if (!fallback) {
        throw redirect({ to: newWorkspaceRoute.to })
      }
      throw redirect({ to: overviewRoute.to, params: { workspaceId: fallback.id } })
    }
    return { workspaces }
  },
  head: ({ matches, match, params }) =>
    pageHead(
      matches,
      match.context.queryClient
        .getQueryData(siteWorkspacesListOptions().queryKey)
        ?.find((workspace) => workspace.id === params.workspaceId)?.name,
    ),
})

import { createFileRoute, redirect } from '@tanstack/react-router'

import { NotFoundPage } from '../../../components/NotFoundPage.tsx'
import { requireWorkspaces } from '../../../guards.ts'
import { Route as indexRoute } from '../../index.tsx'
import { Route as overviewRoute } from './index.tsx'

export const Route = createFileRoute('/workspaces/$workspaceId')({
  staticData: { providesMain: true },
  notFoundComponent: NotFoundPage,
  // Authenticates and verifies the Workspace id is one the user belongs to.
  beforeLoad: async ({ context, params, location }) => {
    const workspaces = await requireWorkspaces(context.queryClient, location.href)
    if (!workspaces.some((w) => w.id === params.workspaceId)) {
      const [fallback] = workspaces
      // The root says where a User in no Workspace goes.
      if (!fallback) {
        throw redirect({ to: indexRoute.to })
      }
      throw redirect({ to: overviewRoute.to, params: { workspaceId: fallback.id } })
    }
    return { workspaces }
  },
})

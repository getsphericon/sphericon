import { createFileRoute, redirect } from '@tanstack/react-router'

import { requireUser } from '../currentUser.ts'
import { OrganizationRole } from '../generated/site-orval/models.ts'
import { requireWorkspaces } from '../guards.ts'
import { i18n } from '../i18n.ts'
import { organizationHome } from '../utils/organizationHome.ts'
import { pageHead } from '../utils/pageHead.ts'
import { Route as billingRoute } from './organizations/$organizationId/billing.tsx'
import { Route as organizationWorkspacesRoute } from './organizations/$organizationId/workspaces.tsx'
import { Route as overviewRoute } from './workspaces/$workspaceId/index.tsx'
import { Route as newWorkspaceRoute } from './workspaces/new.tsx'

export const Route = createFileRoute('/')({
  beforeLoad: async ({ context }) => {
    const [first] = await requireWorkspaces(context.queryClient)
    if (!first) {
      // An Organization's Owner or Billing member in no Workspace starts on its pages (ADR 0411).
      const home = organizationHome(await requireUser(context.queryClient))
      if (home) {
        throw redirect({
          to:
            home.role === OrganizationRole.owner ? organizationWorkspacesRoute.to : billingRoute.to,
          params: { organizationId: home.id },
        })
      }
      throw redirect({ to: newWorkspaceRoute.to })
    }
    throw redirect({ to: overviewRoute.to, params: { workspaceId: first.id } })
  },
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.nav.overview),
    ),
})

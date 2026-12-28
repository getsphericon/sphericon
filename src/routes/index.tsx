import { createFileRoute, redirect } from '@tanstack/react-router'

import { requireUser } from '../currentUser.ts'
import { requireWorkspaces } from '../guards.ts'
import { i18n } from '../i18n.ts'
import { billingOnly } from '../utils/billingOnly.ts'
import { pageHead } from '../utils/pageHead.ts'
import { Route as billingRoute } from './organizations/$organizationId/billing.tsx'
import { Route as overviewRoute } from './workspaces/$workspaceId/index.tsx'
import { Route as newWorkspaceRoute } from './workspaces/new.tsx'

export const Route = createFileRoute('/')({
  beforeLoad: async ({ context }) => {
    const [first] = await requireWorkspaces(context.queryClient)
    if (!first) {
      // A Billing member in no Workspace has one place to be (ADR 0411).
      const me = await requireUser(context.queryClient)
      const billing = billingOnly(me)
      if (billing) {
        throw redirect({ to: billingRoute.to, params: { organizationId: billing.id } })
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

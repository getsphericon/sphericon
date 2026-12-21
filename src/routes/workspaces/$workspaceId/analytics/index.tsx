import { createFileRoute, redirect } from '@tanstack/react-router'

import { getSiteIntegrationsListQueryOptions } from '../../../../generated/site-orval/site-integrations/site-integrations.ts'
import { i18n } from '../../../../i18n.ts'
import { analyticsReportRoutes, landingChannel } from '../../../../utils/analyticsReports.ts'
import { workspacePageHead } from '../../../../utils/pageHead.ts'

// The section has no page of its own: it opens on the report of the Channel the Workspace uses.
export const Route = createFileRoute('/workspaces/$workspaceId/analytics/')({
  beforeLoad: async ({ context, params, search }) => {
    const integrations = await context.queryClient.query(
      getSiteIntegrationsListQueryOptions(params.workspaceId),
    )
    throw redirect({
      to: analyticsReportRoutes[landingChannel(integrations)].to,
      params,
      search,
    })
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.nav.analytics),
    ),
})

import { createFileRoute } from '@tanstack/react-router'

import { getSiteIntegrationsListQueryOptions } from '../../../../generated/site-orval/site-integrations/site-integrations.ts'
import { i18n } from '../../../../i18n.ts'
import { workspacePageHead } from '../../../../utils/pageHead.ts'
import { preload } from '../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/broadcast-series/new')({
  // What the form reads, loaded before the dialog opens: a dialog that loads its fields after it
  // opens loses the focus of its first one.
  loader: async ({ context, params }) => {
    await preload(context.queryClient, getSiteIntegrationsListQueryOptions(params.workspaceId))
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.broadcastSeries.createTitle),
    ),
})

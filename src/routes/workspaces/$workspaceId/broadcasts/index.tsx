import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import { siteIntegrationsListOptions } from '../../../../generated/site/@tanstack/react-query.gen.ts'
import { zBroadcastChannel, zBroadcastStatus } from '../../../../generated/site/zod.gen.ts'
import { archivableSearch, ARCHIVABLE_DEFAULTS, listTextSearch } from '../../../../searchSchemas.ts'
import { broadcastsListQuery } from '../../../../utils/listQueries.ts'
import { preload } from '../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/broadcasts/')({
  // The archived view of the list and its grid state, the list's query as it is, so each is
  // linkable. Absent is the live list of every Channel and status.
  validateSearch: archivableSearch.extend(listTextSearch.shape).extend({
    channel: z.array(zBroadcastChannel).optional().catch(undefined),
    status: z.array(zBroadcastStatus).optional().catch(undefined),
  }),
  search: { middlewares: [stripSearchParams(ARCHIVABLE_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  // The page's list, loaded before the page shows it: a new search keeps the page on screen until
  // its list is in. The Integrations too: the create modal opens on the Channels they send on, and
  // a modal that loads its fields after it opens loses the focus of its first one.
  loader: async ({ context, params, deps }) => {
    await Promise.all([
      preload(context.queryClient, broadcastsListQuery(params.workspaceId, deps)),
      preload(
        context.queryClient,
        siteIntegrationsListOptions({ path: { workspaceId: params.workspaceId } }),
      ),
    ])
  },
})

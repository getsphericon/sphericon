import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import { BroadcastChannel as zBroadcastChannel } from '../../../generated/site-orval/forms.ts'
import { getSiteBroadcastSeriesListQueryOptions } from '../../../generated/site-orval/site-broadcast-series/site-broadcast-series.ts'
import { i18n } from '../../../i18n.ts'
import { archivableSearch, PAGED_DEFAULTS, listTextSearch } from '../../../searchSchemas.ts'
import { broadcastSeriesListParams } from '../../../utils/listParams.ts'
import { workspacePageHead } from '../../../utils/pageHead.ts'
import { preload } from '../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/broadcast-series')({
  // The grid state of the list, the list's query as it is, so it is linkable. Absent is the kept
  // list of every Channel.
  validateSearch: archivableSearch.extend(listTextSearch.shape).extend({
    channel: z.array(zBroadcastChannel).optional().catch(undefined),
  }),
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  loader: async ({ context, params, deps }) => {
    await preload(
      context.queryClient,
      getSiteBroadcastSeriesListQueryOptions(params.workspaceId, broadcastSeriesListParams(deps)),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.nav.broadcastSeries),
    ),
})

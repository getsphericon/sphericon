import { createFileRoute, stripSearchParams } from '@tanstack/react-router'

import {
  getSiteBroadcastSeriesGetQueryOptions,
  getSiteBroadcastSeriesListOccurrencesQueryOptions,
} from '../../../../../generated/site-orval/site-broadcast-series/site-broadcast-series.ts'
import { i18n } from '../../../../../i18n.ts'
import { pagedSearch, PAGED_DEFAULTS } from '../../../../../searchSchemas.ts'
import { broadcastSeriesOccurrencesListParams } from '../../../../../utils/listParams.ts'
import { workspacePageHead } from '../../../../../utils/pageHead.ts'
import { preload, preloadFound } from '../../../../../utils/preload.ts'

export const Route = createFileRoute(
  '/workspaces/$workspaceId/broadcast-series_/$broadcastSeriesId/',
)({
  validateSearch: pagedSearch,
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  loader: async ({ context, params: { workspaceId, broadcastSeriesId }, deps }) => {
    await Promise.all([
      preloadFound(
        context.queryClient,
        getSiteBroadcastSeriesGetQueryOptions(workspaceId, broadcastSeriesId),
      ),
      preload(
        context.queryClient,
        getSiteBroadcastSeriesListOccurrencesQueryOptions(
          workspaceId,
          broadcastSeriesId,
          broadcastSeriesOccurrencesListParams(deps),
        ),
      ),
    ])
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.pageTitles.broadcastSeries),
    ),
})

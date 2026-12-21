import { createFileRoute, stripSearchParams } from '@tanstack/react-router'

import {
  getSiteSegmentContactsListQueryOptions,
  getSiteSegmentsGetQueryOptions,
} from '../../../../../generated/site-orval/site-segments/site-segments.ts'
import { i18n } from '../../../../../i18n.ts'
import { listTextSearch, PAGED_DEFAULTS, pagedSearch } from '../../../../../searchSchemas.ts'
import { segmentContactsListParams } from '../../../../../utils/listParams.ts'
import { workspacePageHead } from '../../../../../utils/pageHead.ts'
import { preload } from '../../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/segments/$segmentId/')({
  // The contacts' text search and page, which the versions tab pages by too.
  validateSearch: listTextSearch.extend(pagedSearch.shape),
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  // Fetched while the link is hovered; a failure is left to the page, which shows it inline.
  loaderDeps: ({ search }) => search,
  loader: async ({ context, params, deps }) => {
    await Promise.all([
      preload(
        context.queryClient,
        getSiteSegmentsGetQueryOptions(params.workspaceId, params.segmentId),
      ),
      preload(
        context.queryClient,
        getSiteSegmentContactsListQueryOptions(
          params.workspaceId,
          params.segmentId,
          segmentContactsListParams(deps),
        ),
      ),
    ])
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.pageTitles.segment),
    ),
})

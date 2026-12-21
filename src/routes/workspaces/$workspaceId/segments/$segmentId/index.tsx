import { createFileRoute, stripSearchParams } from '@tanstack/react-router'

import { siteSegmentsGetOptions } from '../../../../../generated/site/@tanstack/react-query.gen.ts'
import { i18n } from '../../../../../i18n.ts'
import { listTextSearch, PAGED_DEFAULTS, pagedSearch } from '../../../../../searchSchemas.ts'
import { workspacePageHead } from '../../../../../utils/pageHead.ts'
import { preload } from '../../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/segments/$segmentId/')({
  // The contacts' text search and the page of the versions.
  validateSearch: listTextSearch.extend(pagedSearch.shape),
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  // Fetched while the link is hovered; a failure is left to the page, which shows it inline.
  loader: async ({ context, params }) => {
    await preload(
      context.queryClient,
      siteSegmentsGetOptions({
        path: { workspaceId: params.workspaceId, segmentId: params.segmentId },
      }),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.pageTitles.segment),
    ),
})

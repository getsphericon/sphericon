import { createFileRoute } from '@tanstack/react-router'

import { siteSegmentsGetOptions } from '../../../../../generated/site/@tanstack/react-query.gen.ts'
import { i18n } from '../../../../../i18n.ts'
import { listTextSearch } from '../../../../../searchSchemas.ts'
import { workspacePageHead } from '../../../../../utils/pageHead.ts'
import { preload } from '../../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/segments/$segmentId/')({
  validateSearch: listTextSearch,
  // Fetched while the link is hovered; a failure is left to the page, which shows it inline.
  loader: async ({ context, params }) => {
    await preload(
      context.queryClient,
      siteSegmentsGetOptions({ path: { workspaceId: params.workspaceId, id: params.segmentId } }),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.pageTitles.segment),
    ),
})

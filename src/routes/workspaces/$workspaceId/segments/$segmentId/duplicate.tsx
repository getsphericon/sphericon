import { createFileRoute } from '@tanstack/react-router'

import { getSiteSegmentsGetQueryOptions } from '../../../../../generated/site-orval/site-segments/site-segments.ts'
import { i18n } from '../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../utils/pageHead.ts'
import { preload } from '../../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/segments/$segmentId/duplicate')({
  loader: async ({ context, params }) => {
    await preload(
      context.queryClient,
      getSiteSegmentsGetQueryOptions(params.workspaceId, params.segmentId),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.segments.createTitle),
    ),
})

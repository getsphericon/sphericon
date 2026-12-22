import { createFileRoute } from '@tanstack/react-router'

import { getSiteEnrollmentsGetQueryOptions } from '../../../../../../generated/site-orval/site-automations/site-automations.ts'
import { i18n } from '../../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../../utils/pageHead.ts'
import { preload } from '../../../../../../utils/preload.ts'

export const Route = createFileRoute(
  '/workspaces/$workspaceId/automations_/$automationId/enrollments/$enrollmentId',
)({
  loader: async ({ context, params }) => {
    await preload(
      context.queryClient,
      getSiteEnrollmentsGetQueryOptions(params.workspaceId, params.enrollmentId),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.automations.enrollmentTimeline),
    ),
})

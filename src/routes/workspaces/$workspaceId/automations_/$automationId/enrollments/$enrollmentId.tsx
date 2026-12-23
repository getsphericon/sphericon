import { createFileRoute } from '@tanstack/react-router'

import {
  getSiteAutomationsGetQueryOptions,
  getSiteEnrollmentsGetQueryOptions,
} from '../../../../../../generated/site-orval/site-automations/site-automations.ts'
import { i18n } from '../../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../../utils/pageHead.ts'
import { preload } from '../../../../../../utils/preload.ts'

export const Route = createFileRoute(
  '/workspaces/$workspaceId/automations_/$automationId/enrollments/$enrollmentId',
)({
  loader: async ({ context, params }) => {
    await Promise.all([
      preload(
        context.queryClient,
        getSiteEnrollmentsGetQueryOptions(params.workspaceId, params.enrollmentId),
      ),
      preload(
        context.queryClient,
        getSiteAutomationsGetQueryOptions(params.workspaceId, params.automationId),
      ),
    ])
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.automations.enrollmentTimeline),
    ),
})

import { createFileRoute } from '@tanstack/react-router'

import { siteEnrollmentsGetOptions } from '../../../../../../generated/site/@tanstack/react-query.gen.ts'
import { i18n } from '../../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../../utils/pageHead.ts'
import { preload } from '../../../../../../utils/preload.ts'

export const Route = createFileRoute(
  '/workspaces/$workspaceId/automations/$automationId/enrollments/$enrollmentId',
)({
  loader: async ({ context, params }) => {
    await preload(context.queryClient, siteEnrollmentsGetOptions({ path: params }))
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.automations.enrollmentTimeline),
    ),
})

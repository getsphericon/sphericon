import { createFileRoute } from '@tanstack/react-router'

import { siteEnrollmentsGetOptions } from '../../../../../../generated/site/@tanstack/react-query.gen.ts'
import { preload } from '../../../../../../utils/preload.ts'

export const Route = createFileRoute(
  '/workspaces/$workspaceId/automations/$automationId/enrollments/$enrollmentId',
)({
  loader: async ({ context, params }) => {
    await preload(context.queryClient, siteEnrollmentsGetOptions({ path: params }))
  },
})

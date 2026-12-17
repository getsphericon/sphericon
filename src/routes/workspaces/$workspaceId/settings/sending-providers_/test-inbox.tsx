import { createFileRoute } from '@tanstack/react-router'

import { siteIntegrationsListOptions } from '../../../../../generated/site/@tanstack/react-query.gen.ts'
import { preload } from '../../../../../utils/preload.ts'

export const Route = createFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/test-inbox',
)({
  loader: async ({ context: { queryClient }, params: { workspaceId } }) =>
    preload(queryClient, siteIntegrationsListOptions({ path: { workspaceId } })),
})

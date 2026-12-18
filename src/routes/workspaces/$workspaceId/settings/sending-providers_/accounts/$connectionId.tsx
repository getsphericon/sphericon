import { createFileRoute } from '@tanstack/react-router'

import { siteConnectionsGetOptions } from '../../../../../../generated/site/@tanstack/react-query.gen.ts'
import { preloadFound } from '../../../../../../utils/preload.ts'

// A Connection of another Workspace, or one that is gone, is not found: the page is its address.
export const Route = createFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/accounts/$connectionId',
)({
  loader: async ({ context: { queryClient }, params: { workspaceId, connectionId } }) =>
    preloadFound(
      queryClient,
      siteConnectionsGetOptions({ path: { workspaceId, id: connectionId } }),
    ),
})

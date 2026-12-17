import { createFileRoute } from '@tanstack/react-router'

import { siteConnectionsGetOptions } from '../../../../../../generated/site/@tanstack/react-query.gen.ts'
import { preloadFound } from '../../../../../../utils/preload.ts'

export const Route = createFileRoute(
  '/workspaces/$workspaceId/settings/data-sources/stores/$connectionId',
)({
  loader: async ({ context, params: { workspaceId, connectionId } }) =>
    preloadFound(
      context.queryClient,
      siteConnectionsGetOptions({ path: { workspaceId, id: connectionId } }),
    ),
})

import { createFileRoute } from '@tanstack/react-router'

import { siteConnectionsGetOptions } from '../../../../../../../../generated/site/@tanstack/react-query.gen.ts'
import { i18n } from '../../../../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../../../../utils/pageHead.ts'
import { preloadFound } from '../../../../../../../../utils/preload.ts'

// A Connection of another Workspace, or one that is gone, is not found: the page is its address.
export const Route = createFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/accounts/$connectionId_/senders/repair',
)({
  loader: async ({ context: { queryClient }, params: { workspaceId, connectionId } }) =>
    preloadFound(
      queryClient,
      siteConnectionsGetOptions({ path: { workspaceId, id: connectionId } }),
    ),
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.settings.sendingProviders.setupRepair),
    ),
})

import { createFileRoute } from '@tanstack/react-router'

import { siteIntegrationsGetOptions } from '../../../../../../../generated/site/@tanstack/react-query.gen.ts'
import { i18n } from '../../../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../../../utils/pageHead.ts'
import { preloadFound } from '../../../../../../../utils/preload.ts'

export const Route = createFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/senders/$senderId_/credentials',
)({
  loader: async ({ context: { queryClient }, params: { workspaceId, senderId } }) =>
    preloadFound(queryClient, siteIntegrationsGetOptions({ path: { workspaceId, id: senderId } })),
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.settings.integrations.credentials.repairTitle),
    ),
})

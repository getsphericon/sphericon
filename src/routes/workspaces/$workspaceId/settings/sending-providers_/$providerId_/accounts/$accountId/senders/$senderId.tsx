import { createFileRoute } from '@tanstack/react-router'

import { getSiteIntegrationsGetQueryOptions } from '../../../../../../../../../generated/site-orval/site-integrations/site-integrations.ts'
import { i18n } from '../../../../../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../../../../../utils/pageHead.ts'
import { preloadFound } from '../../../../../../../../../utils/preload.ts'

export const Route = createFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/$senderId',
)({
  loader: async ({ context: { queryClient }, params: { workspaceId, senderId } }) =>
    preloadFound(queryClient, getSiteIntegrationsGetQueryOptions(workspaceId, senderId)),
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.settings.sendingProviders.account.title),
    ),
})

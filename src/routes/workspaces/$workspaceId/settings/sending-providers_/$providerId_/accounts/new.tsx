import { createFileRoute } from '@tanstack/react-router'

import {
  getSiteConnectionsCatalogQueryOptions,
  getSiteConnectionsListQueryOptions,
} from '../../../../../../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteIntegrationsListQueryOptions } from '../../../../../../../generated/site-orval/site-integrations/site-integrations.ts'
import { i18n } from '../../../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../../../utils/pageHead.ts'
import { preload } from '../../../../../../../utils/preload.ts'

export const Route = createFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/new',
)({
  loader: async ({ context: { queryClient }, params: { workspaceId } }) => {
    await Promise.all([
      preload(queryClient, getSiteConnectionsCatalogQueryOptions(workspaceId)),
      preload(queryClient, getSiteConnectionsListQueryOptions(workspaceId)),
      preload(queryClient, getSiteIntegrationsListQueryOptions(workspaceId)),
    ])
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.settings.sendingProviders.newAccount.title),
    ),
})

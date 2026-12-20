import { createFileRoute } from '@tanstack/react-router'

import {
  siteConnectionsCatalogOptions,
  siteConnectionsListOptions,
  siteIntegrationsListOptions,
} from '../../../../../../../generated/site/@tanstack/react-query.gen.ts'
import { i18n } from '../../../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../../../utils/pageHead.ts'
import { preload } from '../../../../../../../utils/preload.ts'

export const Route = createFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/new',
)({
  loader: async ({ context: { queryClient }, params: { workspaceId } }) => {
    const path = { workspaceId }
    await Promise.all([
      preload(queryClient, siteConnectionsCatalogOptions({ path })),
      preload(queryClient, siteConnectionsListOptions({ path })),
      preload(queryClient, siteIntegrationsListOptions({ path })),
    ])
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.settings.sendingProviders.newAccount.title),
    ),
})

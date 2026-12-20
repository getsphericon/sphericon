import { createFileRoute } from '@tanstack/react-router'

import { siteConnectionsGetOptions } from '../../../../../../../generated/site/@tanstack/react-query.gen.ts'
import { i18n } from '../../../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../../../utils/pageHead.ts'
import { preloadFound } from '../../../../../../../utils/preload.ts'

// A Connection of another Workspace, or one that is gone, is not found: the page is its address. The
// Provider in the address is the one the Provider's page lists the account under; the page reads the
// account's own.
export const Route = createFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId',
)({
  loader: async ({ context: { queryClient }, params: { workspaceId, accountId } }) =>
    preloadFound(
      queryClient,
      siteConnectionsGetOptions({ path: { workspaceId, connectionId: accountId } }),
    ),
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.settings.sendingProviders.account.title),
    ),
})

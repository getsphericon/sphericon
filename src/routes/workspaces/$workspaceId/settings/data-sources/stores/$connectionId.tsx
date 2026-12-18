import { createFileRoute } from '@tanstack/react-router'

import { siteConnectionsGetOptions } from '../../../../../../generated/site/@tanstack/react-query.gen.ts'
import { i18n } from '../../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../../utils/pageHead.ts'
import { preloadFound } from '../../../../../../utils/preload.ts'

export const Route = createFileRoute(
  '/workspaces/$workspaceId/settings/data-sources/stores/$connectionId',
)({
  loader: async ({ context, params: { workspaceId, connectionId } }) =>
    preloadFound(
      context.queryClient,
      siteConnectionsGetOptions({ path: { workspaceId, id: connectionId } }),
    ),
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.settings.store.overview),
    ),
})

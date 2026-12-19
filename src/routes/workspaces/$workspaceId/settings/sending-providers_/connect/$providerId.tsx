import { createFileRoute } from '@tanstack/react-router'

import { siteConnectionsCatalogOptions } from '../../../../../../generated/site/@tanstack/react-query.gen.ts'
import { i18n } from '../../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../../utils/pageHead.ts'
import { preload } from '../../../../../../utils/preload.ts'

export const Route = createFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/connect/$providerId',
)({
  loader: async ({ context: { queryClient }, params: { workspaceId } }) =>
    preload(queryClient, siteConnectionsCatalogOptions({ path: { workspaceId } })),
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.settings.integrations.create),
    ),
})

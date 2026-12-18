import { createFileRoute } from '@tanstack/react-router'

import { siteIntegrationsListOptions } from '../../../../../generated/site/@tanstack/react-query.gen.ts'
import { i18n } from '../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../utils/pageHead.ts'
import { preload } from '../../../../../utils/preload.ts'

export const Route = createFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/test-inbox',
)({
  loader: async ({ context: { queryClient }, params: { workspaceId } }) =>
    preload(queryClient, siteIntegrationsListOptions({ path: { workspaceId } })),
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.settings.integrations.providers.inbox),
    ),
})

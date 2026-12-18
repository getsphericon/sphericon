import { createFileRoute } from '@tanstack/react-router'

import { siteWebhooksGetOptions } from '../../../../../generated/site/@tanstack/react-query.gen.ts'
import { i18n } from '../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../utils/pageHead.ts'
import { preload } from '../../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/settings/webhooks_/$webhookId')({
  loader: async ({ context: { queryClient }, params: { workspaceId, webhookId } }) =>
    preload(queryClient, siteWebhooksGetOptions({ path: { workspaceId, id: webhookId } })),
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.settings.webhooks.recentDeliveries),
    ),
})

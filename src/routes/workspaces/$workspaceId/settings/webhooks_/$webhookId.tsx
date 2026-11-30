import { createFileRoute } from '@tanstack/react-router'

import { siteWebhooksGetOptions } from '../../../../../generated/site/@tanstack/react-query.gen.ts'
import { preload } from '../../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/settings/webhooks_/$webhookId')({
  loader: async ({ context: { queryClient }, params: { workspaceId, webhookId } }) =>
    preload(queryClient, siteWebhooksGetOptions({ path: { workspaceId, id: webhookId } })),
})

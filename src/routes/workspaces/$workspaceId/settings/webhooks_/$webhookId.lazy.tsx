import { createLazyFileRoute } from '@tanstack/react-router'

import { WebhookDetailPage } from '../../../../../pages/workspace/settings/webhook-detail.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/webhooks_/$webhookId')({
  component: WebhookDetailPage,
})

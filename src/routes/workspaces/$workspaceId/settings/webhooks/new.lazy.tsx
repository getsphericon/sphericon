import { createLazyFileRoute } from '@tanstack/react-router'

import { NewWebhookModal } from '../../../../../pages/workspace/WebhooksSection.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/webhooks/new')({
  component: NewWebhookModal,
})

import { createLazyFileRoute } from '@tanstack/react-router'

import { EmailBroadcastEditPage } from '../../../../../pages/broadcasts/email/edit.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/email-broadcasts/$broadcastId/edit',
)({ component: EmailBroadcastEditPage })

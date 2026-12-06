import { createLazyFileRoute } from '@tanstack/react-router'

import { EmailBroadcastEditPage } from '../../../../../../pages/broadcasts/email/edit.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/broadcasts/email/$broadcastId/edit',
)({ component: EmailBroadcastEditPage })

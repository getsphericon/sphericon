import { createLazyFileRoute } from '@tanstack/react-router'

import { WhatsAppBroadcastEditPage } from '../../../../../pages/broadcasts/whatsapp/edit.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/whatsapp-broadcasts/$broadcastId/edit',
)({ component: WhatsAppBroadcastEditPage })

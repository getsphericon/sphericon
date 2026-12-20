import { createLazyFileRoute } from '@tanstack/react-router'

import { SmsBroadcastEditPage } from '../../../../../pages/broadcasts/sms/edit.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/sms-broadcasts/$broadcastId/edit',
)({ component: SmsBroadcastEditPage })

import { createLazyFileRoute } from '@tanstack/react-router'

import { DeliveryNotificationsPage } from '../../../../../../../pages/workspace/settings/delivery-notifications.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/senders/$senderId_/delivery-notifications',
)({
  component: DeliveryNotificationsPage,
})

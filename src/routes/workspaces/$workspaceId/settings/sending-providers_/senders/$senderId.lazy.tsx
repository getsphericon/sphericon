import { createLazyFileRoute } from '@tanstack/react-router'

import { SendingSenderPage } from '../../../../../../pages/workspace/settings/sending-sender.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/senders/$senderId',
)({
  component: SendingSenderPage,
})

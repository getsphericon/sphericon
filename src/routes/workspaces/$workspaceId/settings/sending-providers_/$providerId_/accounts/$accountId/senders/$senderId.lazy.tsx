import { createLazyFileRoute } from '@tanstack/react-router'

import { SenderModal } from '../../../../../../../../../pages/workspace/settings/sending-sender.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/$senderId',
)({
  component: SenderModal,
})

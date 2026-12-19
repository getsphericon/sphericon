import { createLazyFileRoute } from '@tanstack/react-router'

import { RepairSenderCredentialsPage } from '../../../../../../../pages/workspace/settings/sender-credentials.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/senders/$senderId_/credentials',
)({
  component: RepairSenderCredentialsPage,
})

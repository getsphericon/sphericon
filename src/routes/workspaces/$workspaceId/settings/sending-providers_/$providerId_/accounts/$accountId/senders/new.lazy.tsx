import { createLazyFileRoute } from '@tanstack/react-router'

import { NewSenderModal } from '../../../../../../../../../pages/workspace/settings/new-sending-account-sender.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/new',
)({
  component: NewSenderModal,
})

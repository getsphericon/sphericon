import { createLazyFileRoute } from '@tanstack/react-router'

import { RepairSendingAccountSenderPage } from '../../../../../../../../pages/workspace/settings/new-sending-account-sender.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/accounts/$connectionId_/senders/repair',
)({
  component: RepairSendingAccountSenderPage,
})

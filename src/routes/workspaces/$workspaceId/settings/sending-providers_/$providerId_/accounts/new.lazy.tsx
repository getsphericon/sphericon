import { createLazyFileRoute } from '@tanstack/react-router'

import { NewSendingAccountPage } from '../../../../../../../pages/workspace/settings/new-sending-account.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/new',
)({
  component: NewSendingAccountPage,
})

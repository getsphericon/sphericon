import { createLazyFileRoute } from '@tanstack/react-router'

import { SendingAccountPage } from '../../../../../../pages/workspace/settings/sending-account.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/accounts/$connectionId',
)({
  component: SendingAccountPage,
})

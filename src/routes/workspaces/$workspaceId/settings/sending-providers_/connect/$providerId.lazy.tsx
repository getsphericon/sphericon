import { createLazyFileRoute } from '@tanstack/react-router'

import { ConnectSendingProviderPage } from '../../../../../../pages/workspace/settings/connect-sending-provider.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/connect/$providerId',
)({
  component: ConnectSendingProviderPage,
})

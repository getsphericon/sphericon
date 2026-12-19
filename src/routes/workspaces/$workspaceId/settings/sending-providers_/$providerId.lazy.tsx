import { createLazyFileRoute } from '@tanstack/react-router'

import { SendingProviderPage } from '../../../../../pages/workspace/settings/sending-provider.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/$providerId',
)({
  component: SendingProviderPage,
})

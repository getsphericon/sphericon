import { createLazyFileRoute } from '@tanstack/react-router'

import { ProviderPagePrototype } from '../../../../../pages/workspace/settings/sendingProvidersPrototype/ProviderPagePrototype.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/$providerId',
)({
  component: ProviderPagePrototype,
})

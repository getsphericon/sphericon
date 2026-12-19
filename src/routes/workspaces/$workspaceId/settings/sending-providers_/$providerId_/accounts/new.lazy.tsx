import { createLazyFileRoute } from '@tanstack/react-router'

import { NewAccountPrototype } from '../../../../../../../pages/workspace/settings/sendingProvidersPrototype/NewAccountPrototype.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/new',
)({
  component: NewAccountPrototype,
})

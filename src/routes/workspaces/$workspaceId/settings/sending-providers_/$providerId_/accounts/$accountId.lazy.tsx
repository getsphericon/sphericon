import { createLazyFileRoute } from '@tanstack/react-router'

import { AccountPagePrototype } from '../../../../../../../pages/workspace/settings/sendingProvidersPrototype/AccountPagePrototype.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId',
)({
  component: AccountPagePrototype,
})

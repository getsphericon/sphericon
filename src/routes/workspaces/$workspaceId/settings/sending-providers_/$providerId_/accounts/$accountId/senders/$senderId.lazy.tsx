import { createLazyFileRoute } from '@tanstack/react-router'

import { SenderModalPrototype } from '../../../../../../../../../pages/workspace/settings/sendingProvidersPrototype/SenderModalPrototype.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/$senderId',
)({
  component: SenderModalPrototype,
})

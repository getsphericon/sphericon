import { createLazyFileRoute } from '@tanstack/react-router'

import { NewSenderModalPrototype } from '../../../../../../../../../pages/workspace/settings/sendingProvidersPrototype/NewSenderModalPrototype.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/new',
)({
  component: NewSenderModalPrototype,
})

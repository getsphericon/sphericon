import { createLazyFileRoute } from '@tanstack/react-router'

import { SendingProvidersPage } from '../../../../pages/workspace/settings/sending-providers.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/sending-providers')({
  component: SendingProvidersPage,
})

import { createLazyFileRoute } from '@tanstack/react-router'

import { NewConnectionModal } from '../../../../../../../pages/workspace/settings/IntegrationConnections.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/integrations_/$providerId/connections/new',
)({
  component: NewConnectionModal,
})

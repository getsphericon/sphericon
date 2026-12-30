import { createLazyFileRoute } from '@tanstack/react-router'

import { StoreConnectionModal } from '../../../../../../../pages/workspace/settings/StoreConnections.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/integrations_/$providerId/connections/$connectionId',
)({
  component: StoreConnectionModal,
})

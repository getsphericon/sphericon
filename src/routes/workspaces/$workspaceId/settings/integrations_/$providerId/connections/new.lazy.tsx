import { createLazyFileRoute } from '@tanstack/react-router'

import { NewStoreConnectionModal } from '../../../../../../../pages/workspace/settings/StoreConnections.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/integrations_/$providerId/connections/new',
)({
  component: NewStoreConnectionModal,
})

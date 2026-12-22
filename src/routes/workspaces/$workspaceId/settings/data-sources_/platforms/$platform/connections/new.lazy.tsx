import { createLazyFileRoute } from '@tanstack/react-router'

import { NewStoreConnectionModal } from '../../../../../../../../pages/workspace/settings/StoreConnections.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/data-sources_/platforms/$platform/connections/new',
)({
  component: NewStoreConnectionModal,
})

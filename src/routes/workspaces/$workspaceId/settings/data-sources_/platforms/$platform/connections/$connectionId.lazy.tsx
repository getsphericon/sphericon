import { createLazyFileRoute } from '@tanstack/react-router'

import { StoreConnectionModal } from '../../../../../../../../pages/workspace/settings/StoreConnections.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/data-sources_/platforms/$platform/connections/$connectionId',
)({
  component: StoreConnectionModal,
})

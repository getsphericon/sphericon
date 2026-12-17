import { createLazyFileRoute } from '@tanstack/react-router'

import { ConnectStorePage } from '../../../../../../pages/workspace/settings/connect-store.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/data-sources/connect-store/$providerId',
)({
  component: ConnectStorePage,
})

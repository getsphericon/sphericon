import { createLazyFileRoute } from '@tanstack/react-router'

import { ConnectionsPage } from '../../../../pages/workspace/settings/connections.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/connections')({
  component: ConnectionsPage,
})

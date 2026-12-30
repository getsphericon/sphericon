import { createLazyFileRoute } from '@tanstack/react-router'

import { ConnectedIntegrations } from '../../../../../pages/workspace/settings/integrations.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/integrations/')({
  component: ConnectedIntegrations,
})

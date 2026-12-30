import { createLazyFileRoute } from '@tanstack/react-router'

import { IntegrationsPage } from '../../../../pages/workspace/settings/integrations.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/integrations')({
  component: IntegrationsPage,
})

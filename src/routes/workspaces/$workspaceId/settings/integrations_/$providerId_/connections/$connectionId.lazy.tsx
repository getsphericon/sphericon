import { createLazyFileRoute } from '@tanstack/react-router'

import { IntegrationConnectionPage } from '../../../../../../../pages/workspace/settings/integration-connection.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/integrations_/$providerId_/connections/$connectionId',
)({
  component: IntegrationConnectionPage,
})

import { createLazyFileRoute } from '@tanstack/react-router'

import { IntegrationCredentialsPage } from '../../../../../../pages/workspace/settings/credentials.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/integrations/$integrationId/credentials',
)({ component: IntegrationCredentialsPage })

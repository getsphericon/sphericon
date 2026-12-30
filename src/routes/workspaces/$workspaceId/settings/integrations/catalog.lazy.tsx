import { createLazyFileRoute } from '@tanstack/react-router'

import { IntegrationCatalog } from '../../../../../pages/workspace/settings/IntegrationCatalog.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/integrations/catalog')({
  component: IntegrationCatalog,
})

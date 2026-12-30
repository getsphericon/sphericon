import { createLazyFileRoute } from '@tanstack/react-router'

import { IntegrationCatalogModal } from '../../../../../pages/workspace/settings/IntegrationCatalog.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/integrations/new')({
  component: IntegrationCatalogModal,
})

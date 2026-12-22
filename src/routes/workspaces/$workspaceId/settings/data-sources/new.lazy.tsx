import { createLazyFileRoute } from '@tanstack/react-router'

import { DataSourceCatalogModal } from '../../../../../pages/workspace/settings/DataSourceCatalog.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/data-sources/new')({
  component: DataSourceCatalogModal,
})

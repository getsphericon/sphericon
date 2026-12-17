import { createLazyFileRoute } from '@tanstack/react-router'

import { DataSourcesPage } from '../../../../../pages/workspace/settings/data-sources.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/data-sources/')({
  component: DataSourcesPage,
})

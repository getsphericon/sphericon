import { createFileRoute } from '@tanstack/react-router'

import { NotFoundPage } from '../../../../components/NotFoundPage.tsx'

// The settings area: its pages render under the settings sidebar.
export const Route = createFileRoute('/workspaces/$workspaceId/settings')({
  staticData: { settingsSidebar: true },
  notFoundComponent: NotFoundPage,
})

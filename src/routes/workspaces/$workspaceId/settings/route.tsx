import { createFileRoute } from '@tanstack/react-router'

// The settings area: its pages render under the settings sidebar.
export const Route = createFileRoute('/workspaces/$workspaceId/settings')({
  staticData: { settingsSidebar: true },
})

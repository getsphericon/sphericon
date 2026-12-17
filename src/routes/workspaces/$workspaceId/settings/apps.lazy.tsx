import { createLazyFileRoute } from '@tanstack/react-router'

import { AppsPage } from '../../../../pages/workspace/settings/apps.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/apps')({
  component: AppsPage,
})

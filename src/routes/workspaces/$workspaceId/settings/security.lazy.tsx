import { createLazyFileRoute } from '@tanstack/react-router'

import { SecurityPage } from '../../../../pages/workspace/settings/security.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/security')({
  component: SecurityPage,
})

import { createLazyFileRoute } from '@tanstack/react-router'

import { OrganizationWorkspacesPage } from '../../../pages/organization/workspaces.tsx'

export const Route = createLazyFileRoute('/organizations/$organizationId/workspaces')({
  component: OrganizationWorkspacesPage,
})

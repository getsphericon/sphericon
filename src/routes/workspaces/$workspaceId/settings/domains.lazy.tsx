import { createLazyFileRoute } from '@tanstack/react-router'

import { DomainsPage } from '../../../../pages/workspace/settings/domains.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/domains')({
  component: DomainsPage,
})

import { createLazyFileRoute } from '@tanstack/react-router'

import { OrganizationTokensPage } from '../../../pages/organization/tokens.tsx'

export const Route = createLazyFileRoute('/organizations/$organizationId/tokens')({
  component: OrganizationTokensPage,
})

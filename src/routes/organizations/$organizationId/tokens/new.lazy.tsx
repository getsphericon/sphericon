import { createLazyFileRoute } from '@tanstack/react-router'

import { NewOrganizationTokenModal } from '../../../../pages/organization/tokens.tsx'

export const Route = createLazyFileRoute('/organizations/$organizationId/tokens/new')({
  component: NewOrganizationTokenModal,
})

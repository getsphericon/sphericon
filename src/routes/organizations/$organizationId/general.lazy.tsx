import { createLazyFileRoute } from '@tanstack/react-router'

import { OrganizationGeneralPage } from '../../../pages/organization/general.tsx'

export const Route = createLazyFileRoute('/organizations/$organizationId/general')({
  component: OrganizationGeneralPage,
})

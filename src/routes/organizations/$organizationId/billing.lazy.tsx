import { createLazyFileRoute } from '@tanstack/react-router'

import { OrganizationBillingPage } from '../../../pages/organization/billing.tsx'

export const Route = createLazyFileRoute('/organizations/$organizationId/billing')({
  component: OrganizationBillingPage,
})

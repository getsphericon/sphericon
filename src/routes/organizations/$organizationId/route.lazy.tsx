import { createLazyFileRoute } from '@tanstack/react-router'

import { OrganizationLayout } from '../../../layouts/OrganizationLayout.tsx'

export const Route = createLazyFileRoute('/organizations/$organizationId')({
  component: OrganizationLayout,
})

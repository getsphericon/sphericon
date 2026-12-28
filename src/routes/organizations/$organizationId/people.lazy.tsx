import { createLazyFileRoute } from '@tanstack/react-router'

import { OrganizationPeoplePage } from '../../../pages/organization/people.tsx'

export const Route = createLazyFileRoute('/organizations/$organizationId/people')({
  component: OrganizationPeoplePage,
})

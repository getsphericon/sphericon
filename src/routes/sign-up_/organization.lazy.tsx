import { createLazyFileRoute } from '@tanstack/react-router'

import { NameOrganizationPage } from '../../pages/auth/name-organization.tsx'

export const Route = createLazyFileRoute('/sign-up_/organization')({
  component: NameOrganizationPage,
})

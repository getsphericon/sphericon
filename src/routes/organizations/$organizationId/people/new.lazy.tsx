import { createLazyFileRoute } from '@tanstack/react-router'

import { InvitePeopleModal } from '../../../../pages/organization/InvitePeople.tsx'

export const Route = createLazyFileRoute('/organizations/$organizationId/people/new')({
  component: InvitePeopleModal,
})

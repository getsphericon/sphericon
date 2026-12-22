import { createLazyFileRoute } from '@tanstack/react-router'

import { NewStaffInvitationModal } from '../../../console/invitations.tsx'

export const Route = createLazyFileRoute('/console/_authed/invitations/new')({
  component: NewStaffInvitationModal,
})

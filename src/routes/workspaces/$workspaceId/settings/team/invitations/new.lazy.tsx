import { createLazyFileRoute } from '@tanstack/react-router'

import { NewInvitationModal } from '../../../../../../pages/workspace/InvitationsSection.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/team/invitations/new')({
  component: NewInvitationModal,
})

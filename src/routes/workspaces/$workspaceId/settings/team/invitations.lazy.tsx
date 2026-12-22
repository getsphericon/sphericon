import { createLazyFileRoute } from '@tanstack/react-router'

import { TeamInvitations } from '../../../../../pages/workspace/settings/team.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/team/invitations')({
  component: TeamInvitations,
})

import { createLazyFileRoute } from '@tanstack/react-router'

import { InvitationsPage } from '../../../../../pages/workspace/settings/invitations.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/team_/invitations')({
  component: InvitationsPage,
})

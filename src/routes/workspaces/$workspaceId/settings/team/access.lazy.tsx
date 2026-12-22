import { createLazyFileRoute } from '@tanstack/react-router'

import { TeamAccess } from '../../../../../pages/workspace/settings/team.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/team/access')({
  component: TeamAccess,
})

import { createLazyFileRoute } from '@tanstack/react-router'

import { TeamMembers } from '../../../../../pages/workspace/settings/team.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/team/')({
  component: TeamMembers,
})

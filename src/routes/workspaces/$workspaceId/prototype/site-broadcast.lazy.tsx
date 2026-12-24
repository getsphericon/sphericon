import { createLazyFileRoute } from '@tanstack/react-router'

import { PrototypeSiteBroadcast } from '../../../../pages/prototypeSiteBroadcast/index.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/prototype/site-broadcast')({
  component: PrototypeSiteBroadcast,
})

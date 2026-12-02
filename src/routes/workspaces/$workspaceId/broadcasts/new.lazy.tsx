import { createLazyFileRoute } from '@tanstack/react-router'

import { BroadcastChannelChoicePage } from '../../../../pages/broadcasts/ChannelChoice.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/broadcasts/new')({
  component: BroadcastChannelChoicePage,
})

import { createLazyFileRoute } from '@tanstack/react-router'

import { ChannelsPage } from '../../../../../pages/workspace/channels.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/channels/')({
  component: ChannelsPage,
})

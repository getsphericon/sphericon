import { createLazyFileRoute } from '@tanstack/react-router'

import { LiveEventsPage } from '../../../pages/activity/liveEvents.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/live-events')({
  component: LiveEventsPage,
})

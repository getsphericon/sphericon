import { createLazyFileRoute } from '@tanstack/react-router'

import { EventSourcesPage } from '../../../../../pages/workspace/settings/event-sources.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/tracking/sources')({
  component: EventSourcesPage,
})

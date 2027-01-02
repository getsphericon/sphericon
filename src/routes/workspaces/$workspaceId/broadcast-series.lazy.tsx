import { createLazyFileRoute } from '@tanstack/react-router'

import { BroadcastSeriesListPage } from '../../../pages/broadcasts/series/list.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/broadcast-series')({
  component: BroadcastSeriesListPage,
})

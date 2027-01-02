import { createLazyFileRoute } from '@tanstack/react-router'

import { BroadcastSeriesDetailPage } from '../../../../../pages/broadcasts/series/detail.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/broadcast-series_/$broadcastSeriesId/',
)({ component: BroadcastSeriesDetailPage })

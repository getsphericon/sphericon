import { createLazyFileRoute } from '@tanstack/react-router'

import { NewBroadcastSeriesModal } from '../../../../pages/broadcasts/series/CreateSeriesModal.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/broadcast-series/new')({
  component: NewBroadcastSeriesModal,
})

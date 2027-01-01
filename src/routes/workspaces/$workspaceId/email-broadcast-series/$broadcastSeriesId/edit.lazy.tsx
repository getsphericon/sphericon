import { createLazyFileRoute } from '@tanstack/react-router'

import { EmailSeriesEditPage } from '../../../../../pages/broadcasts/email/editSeries.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/email-broadcast-series/$broadcastSeriesId/edit',
)({ component: EmailSeriesEditPage })

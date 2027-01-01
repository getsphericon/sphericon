import { createLazyFileRoute } from '@tanstack/react-router'

import { SmsSeriesEditPage } from '../../../../../pages/broadcasts/sms/editSeries.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/sms-broadcast-series/$broadcastSeriesId/edit',
)({ component: SmsSeriesEditPage })

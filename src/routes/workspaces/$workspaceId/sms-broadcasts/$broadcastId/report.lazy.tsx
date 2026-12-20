import { createLazyFileRoute } from '@tanstack/react-router'

import { SmsBroadcastReportPage } from '../../../../../pages/broadcasts/sms/report.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/sms-broadcasts/$broadcastId/report',
)({ component: SmsBroadcastReportPage })

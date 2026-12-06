import { createLazyFileRoute } from '@tanstack/react-router'

import { SmsBroadcastReportPage } from '../../../../../../pages/broadcasts/sms/report.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/broadcasts/sms/$broadcastId/report',
)({ component: SmsBroadcastReportPage })

import { createLazyFileRoute } from '@tanstack/react-router'

import { EmailBroadcastReportPage } from '../../../../../pages/broadcasts/email/report.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/email-broadcasts/$broadcastId/report',
)({ component: EmailBroadcastReportPage })

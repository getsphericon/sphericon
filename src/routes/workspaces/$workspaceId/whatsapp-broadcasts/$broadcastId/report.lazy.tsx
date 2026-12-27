import { createLazyFileRoute } from '@tanstack/react-router'

import { WhatsAppBroadcastReportPage } from '../../../../../pages/broadcasts/whatsapp/report.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/whatsapp-broadcasts/$broadcastId/report',
)({ component: WhatsAppBroadcastReportPage })

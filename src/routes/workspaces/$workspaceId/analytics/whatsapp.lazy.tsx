import { createLazyFileRoute } from '@tanstack/react-router'

import { WhatsAppReportPage } from '../../../../pages/workspace/analytics/whatsapp/whatsAppReport.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/analytics/whatsapp')({
  component: WhatsAppReportPage,
})

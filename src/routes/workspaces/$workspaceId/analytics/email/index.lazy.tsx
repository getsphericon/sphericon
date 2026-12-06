import { createLazyFileRoute } from '@tanstack/react-router'

import { EmailReportPage } from '../../../../../pages/workspace/analytics/email/emailReport.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/analytics/email/')({
  component: EmailReportPage,
})

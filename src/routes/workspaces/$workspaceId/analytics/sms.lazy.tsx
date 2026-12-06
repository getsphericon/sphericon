import { createLazyFileRoute } from '@tanstack/react-router'

import { SmsReportPage } from '../../../../pages/workspace/analytics/sms/smsReport.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/analytics/sms')({
  component: SmsReportPage,
})

import { createLazyFileRoute } from '@tanstack/react-router'

import { AutomationReportPage } from '../../../../../pages/automations/report.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/automations/$automationId/report',
)({
  component: AutomationReportPage,
})

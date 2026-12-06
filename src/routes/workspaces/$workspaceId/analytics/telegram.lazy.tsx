import { createLazyFileRoute } from '@tanstack/react-router'

import { TelegramReportPage } from '../../../../pages/workspace/analytics/telegram/telegramReport.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/analytics/telegram')({
  component: TelegramReportPage,
})

import { createLazyFileRoute } from '@tanstack/react-router'

import { TelegramBroadcastReportPage } from '../../../../../../pages/broadcasts/telegram/report.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/broadcasts/telegram/$broadcastId/report',
)({ component: TelegramBroadcastReportPage })

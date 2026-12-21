import { createLazyFileRoute } from '@tanstack/react-router'

import { TelegramBroadcastReportPage } from '../../../../../pages/broadcasts/telegram/report.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/telegram-broadcasts/$broadcastId/report',
)({ component: TelegramBroadcastReportPage })

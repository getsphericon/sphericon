import { createLazyFileRoute } from '@tanstack/react-router'

import { TelegramSeriesEditPage } from '../../../../../pages/broadcasts/telegram/editSeries.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/telegram-broadcast-series/$broadcastSeriesId/edit',
)({ component: TelegramSeriesEditPage })

import { createLazyFileRoute } from '@tanstack/react-router'

import { TelegramBroadcastEditPage } from '../../../../../../pages/broadcasts/telegram/edit.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/broadcasts/telegram/$broadcastId/edit',
)({ component: TelegramBroadcastEditPage })

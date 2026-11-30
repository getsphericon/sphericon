import { createLazyFileRoute } from '@tanstack/react-router'

import { TelegramSettingsPage } from '../../../../../pages/workspace/settings/telegram.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/channels/telegram')({
  component: TelegramSettingsPage,
})

import { createLazyFileRoute } from '@tanstack/react-router'

import { SmsSettingsPage } from '../../../../../pages/workspace/settings/sms.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/channels/sms')({
  component: SmsSettingsPage,
})

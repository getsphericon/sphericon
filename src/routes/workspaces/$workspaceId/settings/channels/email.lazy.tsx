import { createLazyFileRoute } from '@tanstack/react-router'

import { EmailSettingsPage } from '../../../../../pages/workspace/settings/email.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/channels/email')({
  component: EmailSettingsPage,
})

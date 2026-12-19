import { createLazyFileRoute } from '@tanstack/react-router'

import { EditSenderSettingsPage } from '../../../../../../../pages/workspace/settings/sender-credentials.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/senders/$senderId_/edit',
)({
  component: EditSenderSettingsPage,
})

import { createLazyFileRoute } from '@tanstack/react-router'

import { SendingRulesPage } from '../../../../pages/workspace/settings/sending-rules.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/sending-rules')({
  component: SendingRulesPage,
})

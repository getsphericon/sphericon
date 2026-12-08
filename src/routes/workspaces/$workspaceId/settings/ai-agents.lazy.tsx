import { createLazyFileRoute } from '@tanstack/react-router'

import { AiAgentsPage } from '../../../../pages/workspace/settings/ai-agents.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/ai-agents')({
  component: AiAgentsPage,
})

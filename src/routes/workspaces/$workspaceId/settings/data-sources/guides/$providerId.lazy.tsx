import { createLazyFileRoute } from '@tanstack/react-router'

import { WorkflowGuidePage } from '../../../../../../pages/workspace/settings/workflow-guide.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/data-sources/guides/$providerId',
)({
  component: WorkflowGuidePage,
})

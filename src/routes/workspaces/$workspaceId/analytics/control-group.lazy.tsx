import { createLazyFileRoute } from '@tanstack/react-router'

import { ControlGroupPage } from '../../../../pages/workspace/analytics/controlGroup.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/analytics/control-group')({
  component: ControlGroupPage,
})

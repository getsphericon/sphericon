import { createLazyFileRoute } from '@tanstack/react-router'

import { WorkspaceOversight } from '../../../../console/WorkspaceOversight.tsx'

export const Route = createLazyFileRoute('/console/_authed/_enterprise')({
  component: WorkspaceOversight,
})

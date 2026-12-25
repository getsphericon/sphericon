import { createLazyFileRoute } from '@tanstack/react-router'

import { WorkspaceOversight } from '../../../../WorkspaceOversight.tsx'

export const Route = createLazyFileRoute('/console/_authed/_enterprise')({
  component: WorkspaceOversight,
})

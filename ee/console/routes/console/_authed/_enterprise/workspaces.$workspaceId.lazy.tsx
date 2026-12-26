import { createLazyFileRoute } from '@tanstack/react-router'

import { ConsoleWorkspacePage } from '../../../../workspace.tsx'

export const Route = createLazyFileRoute('/console/_authed/_enterprise/workspaces/$workspaceId')({
  component: ConsoleWorkspacePage,
})

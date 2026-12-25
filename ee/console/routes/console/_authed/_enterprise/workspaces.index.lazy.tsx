import { createLazyFileRoute } from '@tanstack/react-router'

import { ConsoleWorkspacesPage } from '../../../../workspaces.tsx'

export const Route = createLazyFileRoute('/console/_authed/_enterprise/workspaces/')({
  component: ConsoleWorkspacesPage,
})

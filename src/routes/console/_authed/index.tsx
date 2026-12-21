import { createFileRoute, redirect } from '@tanstack/react-router'

import { StaffPermission } from '../../../generated/staff-orval/models.ts'
import { i18n } from '../../../i18n.ts'
import { pageHead } from '../../../utils/pageHead.ts'
import { Route as consoleWorkspacesRoute } from './_enterprise/workspaces.index.tsx'

// The console's home. A console that serves the Enterprise sections opens on the Workspaces, as it
// did before the core sections existed (ADR 0063); the core home is for the console without them.
export const Route = createFileRoute('/console/_authed/')({
  beforeLoad: ({ context }) => {
    if (context.enterprise && context.staff.permissions.includes(StaffPermission.workspacesread)) {
      throw redirect({ to: consoleWorkspacesRoute.to })
    }
  },
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.console.home.title),
    ),
})

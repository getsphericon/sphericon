import { createFileRoute, redirect } from '@tanstack/react-router'

import { StaffPermission } from '../../../../generated/staff-orval/models.ts'
import { Route as consoleHomeRoute } from '../index.tsx'

// The Enterprise sections of the console (ADR 0063): reachable only when the server serves them,
// otherwise a link or a typed URL lands on the console home.
export const Route = createFileRoute('/console/_authed/_enterprise')({
  beforeLoad: ({ context }) => {
    if (
      !context.enterprise ||
      !context.staff.permissions.includes(StaffPermission.workspacesread)
    ) {
      throw redirect({ to: consoleHomeRoute.to })
    }
  },
})

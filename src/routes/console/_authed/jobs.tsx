import { createFileRoute, redirect } from '@tanstack/react-router'

import { StaffPermission } from '../../../generated/staff/types.gen.ts'
import { Route as consoleHomeRoute } from './index.tsx'

export const Route = createFileRoute('/console/_authed/jobs')({
  beforeLoad: ({ context }) => {
    if (!context.staff.permissions.includes(StaffPermission.JOBS_READ)) {
      throw redirect({ to: consoleHomeRoute.to })
    }
  },
})

import { createFileRoute, redirect } from '@tanstack/react-router'

import { StaffPermission } from '../../../generated/staff-orval/models.ts'
import { i18n } from '../../../i18n.ts'
import { pageHead } from '../../../utils/pageHead.ts'
import { Route as consoleHomeRoute } from './index.tsx'

export const Route = createFileRoute('/console/_authed/jobs')({
  beforeLoad: ({ context }) => {
    if (!context.staff.permissions.includes(StaffPermission.jobsread)) {
      throw redirect({ to: consoleHomeRoute.to })
    }
  },
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.console.nav.jobs),
    ),
})

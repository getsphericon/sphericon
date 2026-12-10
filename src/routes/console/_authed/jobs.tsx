import { createFileRoute, redirect } from '@tanstack/react-router'
import { z } from 'zod'

import { staffJobsListOptions } from '../../../generated/staff/@tanstack/react-query.gen.ts'
import { StaffPermission } from '../../../generated/staff/types.gen.ts'
import { preload } from '../../../utils/preload.ts'
import { Route as consoleHomeRoute } from './index.tsx'

declare module '@tanstack/react-router' {
  interface HistoryState {
    staffJobsPreviousPage?: boolean
  }
}

export function staffJobsListQuery({ cursor }: { cursor?: string | undefined }) {
  return staffJobsListOptions(cursor ? { query: { cursor } } : undefined)
}

export const Route = createFileRoute('/console/_authed/jobs')({
  validateSearch: z.object({ cursor: z.string().optional().catch(undefined) }),
  loaderDeps: ({ search }) => search,
  beforeLoad: ({ context }) => {
    if (!context.staff.permissions.includes(StaffPermission.JOBS_READ)) {
      throw redirect({ to: consoleHomeRoute.to })
    }
  },
  loader: async ({ context, deps }) => {
    await preload(context.queryClient, staffJobsListQuery(deps))
  },
})

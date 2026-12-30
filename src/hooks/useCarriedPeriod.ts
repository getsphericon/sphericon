import { useMatch } from '@tanstack/react-router'

import { Route as analyticsRoute } from '../routes/workspaces/$workspaceId/analytics/route.tsx'
import { reportPeriodOf } from '../utils/reportPeriod.ts'
import type { ReportPeriod } from '../utils/reportPeriod.ts'

// The period a link from one analytics report to another carries: the chosen one in the analytics
// section, none outside it.
export function useCarriedPeriod(): ReportPeriod | undefined {
  const search = useMatch({
    from: analyticsRoute.id,
    shouldThrow: false,
    select: (match) => match.search,
  })
  return search && reportPeriodOf(search)
}

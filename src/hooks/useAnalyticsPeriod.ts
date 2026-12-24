import { Route as analyticsRoute } from '../routes/workspaces/$workspaceId/analytics/route.tsx'
import { reportPeriodOf } from '../utils/reportPeriod.ts'

// The period every analytics report reads: the section's search params, or the default.
export function useAnalyticsPeriod() {
  return reportPeriodOf(analyticsRoute.useSearch())
}

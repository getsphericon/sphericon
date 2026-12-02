import { Route as analyticsRoute } from '../routes/workspaces/$workspaceId/analytics/route.tsx'
import { DEFAULT_ANALYTICS_RANGE } from '../utils/analyticsRange.ts'

// The window every analytics report reads: the section's `range` search param, or the default.
export function useAnalyticsRange() {
  return analyticsRoute.useSearch({ select: (search) => search.range ?? DEFAULT_ANALYTICS_RANGE })
}

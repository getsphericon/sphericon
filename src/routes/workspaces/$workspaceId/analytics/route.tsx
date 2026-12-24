import { createFileRoute, stripSearchParams } from '@tanstack/react-router'

import { DEFAULT_ANALYTICS_RANGE, reportPeriodSearch } from '../../../../utils/reportPeriod.ts'

// The analytics section: a layout with the shared period. The chosen period lives here, in the
// search params, so every report under it reads the same one and a link carries it.
export const Route = createFileRoute('/workspaces/$workspaceId/analytics')({
  validateSearch: reportPeriodSearch(DEFAULT_ANALYTICS_RANGE),
  search: { middlewares: [stripSearchParams({ range: DEFAULT_ANALYTICS_RANGE })] },
})

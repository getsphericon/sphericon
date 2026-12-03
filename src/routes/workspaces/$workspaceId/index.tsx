import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import { overviewRangeParam, DEFAULT_OVERVIEW_RANGE } from '../../../utils/analyticsRange.ts'

// The overview: its period is the `range` search param once one is picked.
export const Route = createFileRoute('/workspaces/$workspaceId/')({
  validateSearch: z.object({ range: overviewRangeParam }),
  search: { middlewares: [stripSearchParams({ range: DEFAULT_OVERVIEW_RANGE })] },
})

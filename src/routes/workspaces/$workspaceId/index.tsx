import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import { overviewRangeParam, DEFAULT_OVERVIEW_RANGE } from '../../../utils/analyticsRange.ts'

// PROTOTYPE: `variant` picks one of the throwaway overview designs (pages/workspace/overviewPrototype).
const overviewVariant = z
  .enum(['current', 'A', 'A2', 'A3', 'B', 'C', 'D'])
  .default('current')
  .catch('current')

// The overview: its period is the `range` search param once one is picked.
export const Route = createFileRoute('/workspaces/$workspaceId/')({
  validateSearch: z.object({ range: overviewRangeParam, variant: overviewVariant }),
  search: {
    middlewares: [stripSearchParams({ range: DEFAULT_OVERVIEW_RANGE, variant: 'current' })],
  },
})

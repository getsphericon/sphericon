import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { overviewRangeParam } from '../../../utils/analyticsRange.ts'

// The overview: its period is the `range` search param once one is picked.
export const Route = createFileRoute('/workspaces/$workspaceId/')({
  validateSearch: z.object({ range: overviewRangeParam }),
})

import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { analyticsRangeParam } from '../../../../utils/analyticsRange.ts'

// The analytics section: a layout with the shared window. The chosen window lives here, in the
// search params, so every report under it reads the same one and a link carries it.
export const Route = createFileRoute('/workspaces/$workspaceId/analytics')({
  validateSearch: z.object({ range: analyticsRangeParam }),
})

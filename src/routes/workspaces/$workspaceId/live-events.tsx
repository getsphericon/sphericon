import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { zSiteTrackingSource, zSiteTrackingOutcome } from '../../../generated/site/zod.gen.ts'
import { pageParam } from '../../../searchSchemas.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/live-events')({
  validateSearch: z.object({
    source: zSiteTrackingSource.optional(),
    outcome: zSiteTrackingOutcome.optional(),
    action: z.string().optional(),
    identifier: z.string().optional(),
    page: pageParam,
  }),
})

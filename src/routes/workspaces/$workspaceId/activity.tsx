import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import { pageParam, PAGED_DEFAULTS } from '../../../searchSchemas.ts'

// The feed's filters and page, so a filtered feed is linkable: the Events report links to an
// action's raw rows, and a send's report links its unsubscribe count to the action's rows of the
// Broadcast or the Automation.
export const Route = createFileRoute('/workspaces/$workspaceId/activity')({
  validateSearch: z.object({
    action: z.string().optional().catch(undefined),
    broadcastId: z.coerce.string().optional().catch(undefined),
    automationId: z.coerce.string().optional().catch(undefined),
    page: pageParam,
  }),
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
})

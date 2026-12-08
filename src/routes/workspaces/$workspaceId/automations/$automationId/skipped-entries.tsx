import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import { pageParam, PAGED_DEFAULTS } from '../../../../../searchSchemas.ts'
import { skippedEntriesListQuery } from '../../../../../utils/listQueries.ts'
import { preload } from '../../../../../utils/preload.ts'

export const Route = createFileRoute(
  '/workspaces/$workspaceId/automations/$automationId/skipped-entries',
)({
  // The grid's text search, the id of the one contact the list keeps, and the page, so a filtered
  // list is linkable. Coerced because the router parses an all-digit value back to a number.
  validateSearch: z.object({
    search: z.coerce.string().optional().catch(undefined),
    page: pageParam,
  }),
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  // The page's list, loaded before the page shows it: a new search keeps the page on screen until
  // its list is in.
  loader: async ({ context, params, deps }) => {
    await preload(
      context.queryClient,
      skippedEntriesListQuery(params.workspaceId, params.automationId, deps),
    )
  },
})

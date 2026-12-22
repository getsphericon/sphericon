import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import { getSiteSkippedEntriesListQueryOptions } from '../../../../../generated/site-orval/site-automations/site-automations.ts'
import { i18n } from '../../../../../i18n.ts'
import { pageParam, PAGED_DEFAULTS } from '../../../../../searchSchemas.ts'
import { skippedEntriesListParams } from '../../../../../utils/listParams.ts'
import { workspacePageHead } from '../../../../../utils/pageHead.ts'
import { preload } from '../../../../../utils/preload.ts'

export const Route = createFileRoute(
  '/workspaces/$workspaceId/automations_/$automationId/skipped-entries',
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
      getSiteSkippedEntriesListQueryOptions(
        params.workspaceId,
        params.automationId,
        skippedEntriesListParams(deps),
      ),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.automations.skippedEntriesTitle),
    ),
})

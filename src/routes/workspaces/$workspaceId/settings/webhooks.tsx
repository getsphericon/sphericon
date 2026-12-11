import { createFileRoute, stripSearchParams } from '@tanstack/react-router'

import { pagedSearch, listTextSearch, PAGED_DEFAULTS } from '../../../../searchSchemas.ts'
import { webhooksListQuery } from '../../../../utils/listQueries.ts'
import { preload } from '../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/settings/webhooks')({
  validateSearch: pagedSearch.extend(listTextSearch.shape),
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  // The page's list, loaded before the page shows it: a new page or search keeps the page on screen
  // until its list is in.
  loader: async ({ context, params, deps }) => {
    await preload(context.queryClient, webhooksListQuery(params.workspaceId, deps))
  },
})

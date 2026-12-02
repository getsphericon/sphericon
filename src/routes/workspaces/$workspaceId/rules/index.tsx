import { createFileRoute } from '@tanstack/react-router'

import { listTextSearch, pagedSearch } from '../../../../searchSchemas.ts'
import { rulesListQuery } from '../../../../utils/listQueries.ts'
import { preload } from '../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/rules/')({
  validateSearch: pagedSearch.extend(listTextSearch.shape),
  loaderDeps: ({ search }) => search,
  // The page's list, loaded before the page shows it: a new search keeps the page on screen until
  // its list is in.
  loader: async ({ context, params, deps }) => {
    await preload(context.queryClient, rulesListQuery(params.workspaceId, deps))
  },
})

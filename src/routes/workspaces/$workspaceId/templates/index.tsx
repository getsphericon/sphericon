import { createFileRoute } from '@tanstack/react-router'

import { listTextSearch, pagedSearch } from '../../../../searchSchemas.ts'
import { templatesListQuery } from '../../../../utils/listQueries.ts'
import { preload } from '../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/templates/')({
  validateSearch: pagedSearch.extend(listTextSearch.shape),
  loaderDeps: ({ search }) => search,
  // The page's list, loaded before the page shows it: a new search keeps the page on screen until
  // its list is in.
  loader: async ({ context, params, deps }) => {
    await preload(context.queryClient, templatesListQuery(params.workspaceId, deps))
  },
})

import { createFileRoute, stripSearchParams } from '@tanstack/react-router'

import { listTextSearch, archivableSearch, ARCHIVABLE_DEFAULTS } from '../../../../searchSchemas.ts'
import { segmentsListQuery } from '../../../../utils/listQueries.ts'
import { preload } from '../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/segments/')({
  // The archived view of the list, so it is linkable. Absent is the live list.
  validateSearch: archivableSearch.extend(listTextSearch.shape),
  search: { middlewares: [stripSearchParams(ARCHIVABLE_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  // The page's list, loaded before the page shows it: a new search keeps the page on screen until
  // its list is in.
  loader: async ({ context, params, deps }) => {
    await preload(context.queryClient, segmentsListQuery(params.workspaceId, deps))
  },
})

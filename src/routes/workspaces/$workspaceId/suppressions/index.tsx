import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import { listTextSearch, pagedSearch, PAGED_DEFAULTS } from '../../../../searchSchemas.ts'
import { suppressionsListQuery } from '../../../../utils/listQueries.ts'
import { preload } from '../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/suppressions/')({
  validateSearch: pagedSearch
    .extend(listTextSearch.shape)
    .extend({ lifted: z.boolean().default(false).catch(false) }),
  search: { middlewares: [stripSearchParams({ ...PAGED_DEFAULTS, lifted: false })] },
  loaderDeps: ({ search }) => search,
  // The page's list, loaded before the page shows it: a new search keeps the page on screen until
  // its list is in.
  loader: async ({ context, params, deps }) => {
    await preload(context.queryClient, suppressionsListQuery(params.workspaceId, deps))
  },
})

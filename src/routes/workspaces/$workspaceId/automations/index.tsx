import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import {
  zSiteAutomationState,
  zSiteAutomationsSort,
  zSortDirection,
} from '../../../../generated/site/zod.gen.ts'
import { archivableSearch, ARCHIVABLE_DEFAULTS, listTextSearch } from '../../../../searchSchemas.ts'
import { automationsListQuery } from '../../../../utils/listQueries.ts'
import { preload } from '../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/automations/')({
  // The archived view, the grid state and the order of the list, the list's query as it is, so
  // each is linkable. Absent is the live list of every state, the newest first.
  validateSearch: archivableSearch.extend(listTextSearch.shape).extend({
    state: z.array(zSiteAutomationState).optional().catch(undefined),
    sort: zSiteAutomationsSort.optional().catch(undefined),
    direction: zSortDirection.optional().catch(undefined),
  }),
  search: { middlewares: [stripSearchParams(ARCHIVABLE_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  // The page's list, loaded before the page shows it: a new search keeps the page on screen until
  // its list is in.
  loader: async ({ context, params, deps }) => {
    await preload(context.queryClient, automationsListQuery(params.workspaceId, deps))
  },
})

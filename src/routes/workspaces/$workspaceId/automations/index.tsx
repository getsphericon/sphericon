import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import {
  SiteAutomationState as zSiteAutomationState,
  SiteAutomationsSort as zSiteAutomationsSort,
  SortDirection as zSortDirection,
} from '../../../../generated/site-orval/forms.ts'
import { SiteAutomationsSort } from '../../../../generated/site-orval/models.ts'
import { getSiteAutomationsListQueryOptions } from '../../../../generated/site-orval/site-automations/site-automations.ts'
import { i18n } from '../../../../i18n.ts'
import { archivableSearch, PAGED_DEFAULTS, listTextSearch } from '../../../../searchSchemas.ts'
import { automationsListParams } from '../../../../utils/listParams.ts'
import { workspacePageHead } from '../../../../utils/pageHead.ts'
import { preload } from '../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/automations/')({
  // The grid state and the order of the list, the list's query as it is, so each is linkable.
  // Absent is the kept list of every state, the last changed first (Created stays an order to ask for).
  validateSearch: archivableSearch.extend(listTextSearch.shape).extend({
    state: z.array(zSiteAutomationState).optional().catch(undefined),
    sort: zSiteAutomationsSort
      .default(SiteAutomationsSort.updatedAt)
      .catch(SiteAutomationsSort.updatedAt),
    direction: zSortDirection.optional().catch(undefined),
  }),
  search: {
    middlewares: [stripSearchParams({ ...PAGED_DEFAULTS, sort: SiteAutomationsSort.updatedAt })],
  },
  loaderDeps: ({ search }) => search,
  // The page's list, loaded before the page shows it: a new search keeps the page on screen until
  // its list is in.
  loader: async ({ context, params, deps }) => {
    await preload(
      context.queryClient,
      getSiteAutomationsListQueryOptions(params.workspaceId, automationsListParams(deps)),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.nav.automations),
    ),
})

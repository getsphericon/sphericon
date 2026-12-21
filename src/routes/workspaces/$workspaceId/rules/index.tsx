import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import { getSiteRulesListQueryOptions } from '../../../../generated/site-orval/site-rules/site-rules.ts'
import { SiteRulesSort } from '../../../../generated/site/types.gen.ts'
import {
  zSiteRuleState,
  zSiteRulesSort,
  zSortDirection,
} from '../../../../generated/site/zod.gen.ts'
import { i18n } from '../../../../i18n.ts'
import { listTextSearch, pagedSearch, PAGED_DEFAULTS } from '../../../../searchSchemas.ts'
import { rulesListParams } from '../../../../utils/listParams.ts'
import { workspacePageHead } from '../../../../utils/pageHead.ts'
import { preload } from '../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/rules/')({
  // The grid state and the order of the list, the list's query as it is, so each is linkable.
  // Absent is every state, the last changed first.
  validateSearch: pagedSearch.extend(listTextSearch.shape).extend({
    state: z.array(zSiteRuleState).optional().catch(undefined),
    sort: zSiteRulesSort.default(SiteRulesSort.UPDATED_AT).catch(SiteRulesSort.UPDATED_AT),
    direction: zSortDirection.optional().catch(undefined),
  }),
  search: {
    middlewares: [stripSearchParams({ ...PAGED_DEFAULTS, sort: SiteRulesSort.UPDATED_AT })],
  },
  loaderDeps: ({ search }) => search,
  // The page's list, loaded before the page shows it: a new search keeps the page on screen until
  // its list is in.
  loader: async ({ context, params, deps }) => {
    await preload(
      context.queryClient,
      getSiteRulesListQueryOptions(params.workspaceId, rulesListParams(deps)),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.nav.rules),
    ),
})

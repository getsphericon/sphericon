import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import * as z from 'zod'

import { AdSpendOrigin as zAdSpendOrigin } from '../../../../generated/site-orval/forms.ts'
import type { SiteAdSpendListParams } from '../../../../generated/site-orval/models.ts'
import { getSiteAdSpendListQueryOptions } from '../../../../generated/site-orval/site-ad-spend/site-ad-spend.ts'
import { i18n } from '../../../../i18n.ts'
import { listTextSearch, PAGED_DEFAULTS, pagedSearch } from '../../../../searchSchemas.ts'
import { workspacePageHead } from '../../../../utils/pageHead.ts'
import { preload } from '../../../../utils/preload.ts'

const searchSchema = pagedSearch.extend(listTextSearch.shape).extend({
  origin: z.array(zAdSpendOrigin).optional().catch(undefined),
})

export function adSpendListParams({
  page,
  search,
  origin,
}: z.output<typeof searchSchema>): SiteAdSpendListParams {
  return {
    ...(page !== PAGED_DEFAULTS.page && { page }),
    ...(search && { search }),
    ...(origin && { origin }),
  }
}

export const Route = createFileRoute('/workspaces/$workspaceId/analytics/ad-spend')({
  // The grid state of the list, so it is linkable.
  validateSearch: searchSchema,
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => adSpendListParams(search),
  // The page's list, loaded before the page shows it: a new search keeps the page on screen until
  // its list is in.
  loader: async ({ context, params, deps }) => {
    await preload(context.queryClient, getSiteAdSpendListQueryOptions(params.workspaceId, deps))
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.adSpend.title),
    ),
})

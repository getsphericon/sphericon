import { createFileRoute, stripSearchParams } from '@tanstack/react-router'

import { getSiteAdSpendLoadsListQueryOptions } from '../../../../../generated/site-orval/site-ad-spend/site-ad-spend.ts'
import { i18n } from '../../../../../i18n.ts'
import { PAGED_DEFAULTS, pagedSearch } from '../../../../../searchSchemas.ts'
import { workspacePageHead } from '../../../../../utils/pageHead.ts'
import { preload } from '../../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/analytics/ad-spend_/imports')({
  validateSearch: pagedSearch,
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search: { page } }) => ({ page }),
  // The page's list, loaded before the page shows it.
  loader: async ({ context, params, deps }) => {
    await preload(
      context.queryClient,
      getSiteAdSpendLoadsListQueryOptions(params.workspaceId, deps),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.adSpend.imports.title),
    ),
})

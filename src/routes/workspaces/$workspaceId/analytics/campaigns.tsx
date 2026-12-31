import { createFileRoute, stripSearchParams } from '@tanstack/react-router'

import { getSiteAnalyticsCampaignsQueryOptions } from '../../../../generated/site-orval/site-analytics/site-analytics.ts'
import { i18n } from '../../../../i18n.ts'
import { PAGED_DEFAULTS, pagedSearch } from '../../../../searchSchemas.ts'
import { workspacePageHead } from '../../../../utils/pageHead.ts'
import { preload } from '../../../../utils/preload.ts'
import { reportPeriodOf } from '../../../../utils/reportPeriod.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/analytics/campaigns')({
  // The page of the rows, so it is linkable; the period is the section's.
  validateSearch: pagedSearch,
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => ({ ...reportPeriodOf(search), page: search.page }),
  // The report, loaded before the page shows it: another period or page keeps this one on screen until then.
  loader: async ({ context, params, deps }) => {
    await preload(
      context.queryClient,
      getSiteAnalyticsCampaignsQueryOptions(params.workspaceId, deps),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.analytics.campaigns.title),
    ),
})

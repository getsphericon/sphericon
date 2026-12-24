import { createFileRoute, stripSearchParams } from '@tanstack/react-router'

import {
  getSiteAutomationsGetQueryOptions,
  getSiteAutomationReportsGetQueryOptions,
  getSiteEnrollmentsListQueryOptions,
} from '../../../../../generated/site-orval/site-automations/site-automations.ts'
import { i18n } from '../../../../../i18n.ts'
import { listTextSearch, pagedSearch, PAGED_DEFAULTS } from '../../../../../searchSchemas.ts'
import { enrollmentsListParams } from '../../../../../utils/listParams.ts'
import { workspacePageHead } from '../../../../../utils/pageHead.ts'
import { preload } from '../../../../../utils/preload.ts'
import { DEFAULT_AUTOMATION_PERIOD } from '../../../../../utils/reportPeriod.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/automations_/$automationId/report')({
  validateSearch: pagedSearch.extend(listTextSearch.shape),
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  // Fetched while the link is hovered, with the page of its list; a failure is left to the page,
  // which shows it inline.
  loader: async ({ context, params, deps }) => {
    await Promise.all([
      preload(
        context.queryClient,
        getSiteAutomationsGetQueryOptions(params.workspaceId, params.automationId),
      ),
      // The report's figures for the period the page opens with.
      preload(
        context.queryClient,
        getSiteAutomationReportsGetQueryOptions(
          params.workspaceId,
          params.automationId,
          DEFAULT_AUTOMATION_PERIOD,
        ),
      ),
      preload(
        context.queryClient,
        getSiteEnrollmentsListQueryOptions(
          params.workspaceId,
          params.automationId,
          enrollmentsListParams(deps),
        ),
      ),
    ])
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.pageTitles.automationReport),
    ),
})

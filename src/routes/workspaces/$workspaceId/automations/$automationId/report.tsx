import { createFileRoute, stripSearchParams } from '@tanstack/react-router'

import {
  siteAutomationReportsGetOptions,
  siteAutomationsGetOptions,
} from '../../../../../generated/site/@tanstack/react-query.gen.ts'
import { i18n } from '../../../../../i18n.ts'
import { listTextSearch, pagedSearch, PAGED_DEFAULTS } from '../../../../../searchSchemas.ts'
import { enrollmentsListQuery } from '../../../../../utils/listQueries.ts'
import { workspacePageHead } from '../../../../../utils/pageHead.ts'
import { preload } from '../../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/automations/$automationId/report')({
  validateSearch: pagedSearch.extend(listTextSearch.shape),
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  // Fetched while the link is hovered, with the page of its list; a failure is left to the page,
  // which shows it inline.
  loader: async ({ context, params, deps }) => {
    await Promise.all([
      preload(
        context.queryClient,
        siteAutomationsGetOptions({
          path: { workspaceId: params.workspaceId, automationId: params.automationId },
        }),
      ),
      // The report's figures for its default period, which the page reads first.
      preload(
        context.queryClient,
        siteAutomationReportsGetOptions({
          path: { workspaceId: params.workspaceId, automationId: params.automationId },
        }),
      ),
      preload(
        context.queryClient,
        enrollmentsListQuery(params.workspaceId, params.automationId, deps),
      ),
    ])
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.pageTitles.automationReport),
    ),
})

import { createFileRoute, stripSearchParams } from '@tanstack/react-router'

import {
  getSiteAutomationsGetQueryOptions,
  getSiteEnrollmentsListQueryOptions,
} from '../../../../../generated/site-orval/site-automations/site-automations.ts'
import { getSiteBrandKitGetQueryOptions } from '../../../../../generated/site-orval/site-brand-kit/site-brand-kit.ts'
import { i18n } from '../../../../../i18n.ts'
import { listTextSearch, pagedSearch, PAGED_DEFAULTS } from '../../../../../searchSchemas.ts'
import { failedEnrollmentsListParams } from '../../../../../utils/listParams.ts'
import { workspacePageHead } from '../../../../../utils/pageHead.ts'
import { preload } from '../../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/automations_/$automationId/edit')({
  // The page and the search of the failed Enrollments the editor lists in a drawer.
  validateSearch: pagedSearch.extend(listTextSearch.shape),
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  // Fetched while the link is hovered; a failure is left to the page, which shows it inline.
  loader: async ({ context, params, deps }) => {
    await Promise.all([
      preload(
        context.queryClient,
        getSiteAutomationsGetQueryOptions(params.workspaceId, params.automationId),
      ),
      // The Brand kit's style is what a new email step is written in (ADR 0218).
      preload(context.queryClient, getSiteBrandKitGetQueryOptions(params.workspaceId)),
      // The failed Enrollments of the drawer, which also give the count on its button.
      preload(
        context.queryClient,
        getSiteEnrollmentsListQueryOptions(
          params.workspaceId,
          params.automationId,
          failedEnrollmentsListParams(deps),
        ),
      ),
    ])
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.pageTitles.editAutomations),
    ),
})

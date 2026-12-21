import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import {
  getSiteRulesGetQueryOptions,
  getSiteRuleFiringsListQueryOptions,
} from '../../../../../generated/site-orval/site-rules/site-rules.ts'
import { i18n } from '../../../../../i18n.ts'
import { listTextSearch, pagedSearch, PAGED_DEFAULTS } from '../../../../../searchSchemas.ts'
import { ruleFiringsListParams } from '../../../../../utils/listParams.ts'
import { workspacePageHead } from '../../../../../utils/pageHead.ts'
import { preload } from '../../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/rules/$ruleId/')({
  validateSearch: pagedSearch.extend(listTextSearch.shape).extend({
    action: z.string().optional().catch(undefined),
  }),
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  // Fetched while the link is hovered, with the page of its list; a failure is left to the page,
  // which shows it inline.
  loader: async ({ context, params, deps }) => {
    await Promise.all([
      preload(context.queryClient, getSiteRulesGetQueryOptions(params.workspaceId, params.ruleId)),
      preload(
        context.queryClient,
        getSiteRuleFiringsListQueryOptions(
          params.workspaceId,
          params.ruleId,
          ruleFiringsListParams(deps),
        ),
      ),
    ])
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.pageTitles.rule),
    ),
})

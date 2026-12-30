import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import type * as z from 'zod'

import type { SiteTopicsListParams } from '../../../../generated/site-orval/models.ts'
import { getSiteTopicsListQueryOptions } from '../../../../generated/site-orval/site-topics/site-topics.ts'
import { i18n } from '../../../../i18n.ts'
import { archivableSearch, listTextSearch, PAGED_DEFAULTS } from '../../../../searchSchemas.ts'
import { workspacePageHead } from '../../../../utils/pageHead.ts'
import { preload } from '../../../../utils/preload.ts'

const searchSchema = archivableSearch.extend({
  search: listTextSearch.shape.search.transform((search) => search?.trim() || undefined),
})

export function topicListParams({
  page,
  archived,
  search,
}: z.output<typeof searchSchema>): SiteTopicsListParams {
  return {
    ...(page !== PAGED_DEFAULTS.page && { page }),
    ...(archived && { archived }),
    ...(search && { search }),
  }
}

export const Route = createFileRoute('/workspaces/$workspaceId/settings/topics')({
  // The grid state of the list, so it is linkable. Absent is the kept list.
  validateSearch: searchSchema,
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => topicListParams(search),
  // The page's list, loaded before the page shows it: a new search keeps the page on screen until
  // its list is in.
  loader: async ({ context, params, deps }) => {
    await preload(context.queryClient, getSiteTopicsListQueryOptions(params.workspaceId, deps))
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.nav.topics),
    ),
})

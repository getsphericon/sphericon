import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import type * as z from 'zod'

import { getSiteTopicsListQueryOptions } from '../../../../generated/site-orval/site-topics/site-topics.ts'
import { i18n } from '../../../../i18n.ts'
import { listTextSearch, archivableSearch, PAGED_DEFAULTS } from '../../../../searchSchemas.ts'
import { workspacePageHead } from '../../../../utils/pageHead.ts'
import { preload } from '../../../../utils/preload.ts'

const searchSchema = archivableSearch.extend(listTextSearch.shape)

export function topicListParams({ page, archived, search }: z.output<typeof searchSchema>) {
  return { page, pageSize: 10, ...(archived && { archived }), ...(search && { search }) }
}

export const Route = createFileRoute('/workspaces/$workspaceId/topics/')({
  // The grid state of the list, so it is linkable. Absent is the kept list.
  validateSearch: searchSchema,
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  // The page's list, loaded before the page shows it: a new search keeps the page on screen until
  // its list is in.
  loader: async ({ context, params, deps }) => {
    await preload(
      context.queryClient,
      getSiteTopicsListQueryOptions(params.workspaceId, topicListParams(deps)),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.nav.topics),
    ),
})

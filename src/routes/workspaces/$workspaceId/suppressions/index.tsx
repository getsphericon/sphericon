import { createFileRoute, stripSearchParams } from '@tanstack/react-router'

import { getSiteSuppressionsListQueryOptions } from '../../../../generated/site-orval/site-suppressions/site-suppressions.ts'
import { i18n } from '../../../../i18n.ts'
import {
  listTextSearch,
  pagedSearch,
  PAGED_DEFAULTS,
  toggleFilterParam,
} from '../../../../searchSchemas.ts'
import { suppressionsListParams } from '../../../../utils/listParams.ts'
import { workspacePageHead } from '../../../../utils/pageHead.ts'
import { preload } from '../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/suppressions/')({
  // The grid state of the list, so it is linkable: `lifted` is the chip that lists the lifted
  // suppressions instead of the active ones. Absent is the active list.
  validateSearch: pagedSearch.extend(listTextSearch.shape).extend({ lifted: toggleFilterParam }),
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  // The page's list, loaded before the page shows it: a new search keeps the page on screen until
  // its list is in.
  loader: async ({ context, params, deps }) => {
    await preload(
      context.queryClient,
      getSiteSuppressionsListQueryOptions(params.workspaceId, suppressionsListParams(deps)),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.nav.suppressions),
    ),
})

import { createFileRoute, stripSearchParams } from '@tanstack/react-router'

import { i18n } from '../../../../i18n.ts'
import { listTextSearch, archivableSearch, PAGED_DEFAULTS } from '../../../../searchSchemas.ts'
import { onsiteFormsListQuery } from '../../../../utils/listQueries.ts'
import { workspacePageHead } from '../../../../utils/pageHead.ts'
import { preload } from '../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/onsite-forms/')({
  // The grid state of the list, so it is linkable. Absent is the kept list.
  validateSearch: archivableSearch.extend(listTextSearch.shape),
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  // The page's list, loaded before the page shows it: a new search keeps the page on screen until
  // its list is in.
  loader: async ({ context, params, deps }) => {
    await preload(context.queryClient, onsiteFormsListQuery(params.workspaceId, deps))
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.nav.onsiteForms),
    ),
})

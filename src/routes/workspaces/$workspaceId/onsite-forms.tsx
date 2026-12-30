import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import {
  SiteOnsiteFormPurpose as zSiteOnsiteFormPurpose,
  SiteOnsiteFormsSort as zSiteOnsiteFormsSort,
  SortDirection as zSortDirection,
} from '../../../generated/site-orval/forms.ts'
import { getSiteOnsiteFormsListQueryOptions } from '../../../generated/site-orval/site-on-site-forms/site-on-site-forms.ts'
import { i18n } from '../../../i18n.ts'
import { listTextSearch, archivableSearch, PAGED_DEFAULTS } from '../../../searchSchemas.ts'
import { onsiteFormsListParams } from '../../../utils/listParams.ts'
import { workspacePageHead } from '../../../utils/pageHead.ts'
import { preload } from '../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/onsite-forms')({
  // The grid state and the order of the list, so it is linkable. Absent is the kept list of forms
  // and banners, the newest first.
  validateSearch: archivableSearch.extend(listTextSearch.shape).extend({
    purpose: z.array(zSiteOnsiteFormPurpose).optional().catch(undefined),
    sort: zSiteOnsiteFormsSort.optional().catch(undefined),
    direction: zSortDirection.optional().catch(undefined),
  }),
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  // The page's list, loaded before the page shows it: a new search keeps the page on screen until
  // its list is in.
  loader: async ({ context, params, deps }) => {
    await preload(
      context.queryClient,
      getSiteOnsiteFormsListQueryOptions(params.workspaceId, onsiteFormsListParams(deps)),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.nav.onsite),
    ),
})

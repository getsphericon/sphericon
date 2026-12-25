import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import { i18n } from '#core/i18n.ts'
import { listTextSearch, pagedSearch, PAGED_DEFAULTS } from '#core/searchSchemas.ts'
import { pageHead } from '#core/utils/pageHead.ts'
import { preload } from '#core/utils/preload.ts'

import { StaffWorkspaceReview as zStaffWorkspaceReview } from '../../../../generated/staffee-orval/forms.ts'
import { getStaffWorkspacesListQueryOptions } from '../../../../generated/staffee-orval/staffmember-workspaces/staffmember-workspaces.ts'
import { staffWorkspacesListParams } from '../../../../listParams.ts'

export const Route = createFileRoute('/console/_authed/_enterprise/workspaces/')({
  // The page, the text search and the review filter of the list, so each is linkable.
  validateSearch: pagedSearch.extend(listTextSearch.shape).extend({
    review: z.array(zStaffWorkspaceReview).optional().catch(undefined),
  }),
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  // The page's list, loaded before the page shows it: a new search keeps the page on screen until
  // its list is in.
  loader: async ({ context, deps }) => {
    await preload(
      context.queryClient,
      getStaffWorkspacesListQueryOptions(staffWorkspacesListParams(deps)),
    )
  },
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.nav.workspaces, { ns: 'edition' }),
    ),
})

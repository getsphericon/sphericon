import { createFileRoute } from '@tanstack/react-router'

import { zStaffWorkspaceReview } from '../../../../generated/staffee/zod.gen.ts'
import { listTextSearch, pagedSearch } from '../../../../searchSchemas.ts'

export const Route = createFileRoute('/console/_authed/_enterprise/workspaces/')({
  // The page, the text search and the review filter of the list, so each is linkable.
  validateSearch: pagedSearch.extend(listTextSearch.shape).extend({
    review: zStaffWorkspaceReview.optional().catch(undefined),
  }),
})

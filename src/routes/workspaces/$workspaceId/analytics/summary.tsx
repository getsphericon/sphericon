import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { i18n } from '../../../../i18n.ts'
import { workspacePageHead } from '../../../../utils/pageHead.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/analytics/summary')({
  // The Result the page answers for; absent or gone from the list, the first one (pickedResult).
  validateSearch: z.object({ result: z.coerce.string().optional().catch(undefined) }),
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.analytics.nav.summary),
    ),
})

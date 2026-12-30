import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { i18n } from '../../../../i18n.ts'
import { workspacePageHead } from '../../../../utils/pageHead.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/analytics/recent-activity')({
  validateSearch: z.object({ day: z.iso.date().optional().catch(undefined) }),
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.pageTabs.recentlyActive),
    ),
})

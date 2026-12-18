import { createFileRoute } from '@tanstack/react-router'

import { i18n } from '../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../utils/pageHead.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/analytics/email/opens-by-hour')({
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.analytics.nav.opensByHour),
    ),
})

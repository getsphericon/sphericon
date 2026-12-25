import { createFileRoute, redirect } from '@tanstack/react-router'

import { i18n } from '../../../../i18n.ts'
import { workspacePageHead } from '../../../../utils/pageHead.ts'
import { Route as summaryRoute } from './summary.tsx'

// The section has no page of its own: it opens on its first report.
export const Route = createFileRoute('/workspaces/$workspaceId/analytics/')({
  beforeLoad: ({ params, search }) => {
    throw redirect({ to: summaryRoute.to, params, search })
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.nav.analytics),
    ),
})

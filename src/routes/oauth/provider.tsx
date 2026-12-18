import { createFileRoute } from '@tanstack/react-router'

import { requireWorkspaces } from '../../guards.ts'
import { i18n } from '../../i18n.ts'
import { pageHead } from '../../utils/pageHead.ts'

export const Route = createFileRoute('/oauth/provider')({
  beforeLoad: async ({ context, location }) => {
    await requireWorkspaces(context.queryClient, location.href)
  },
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.settings.connectionOAuth.title),
    ),
})

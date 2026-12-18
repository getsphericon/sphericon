import { createFileRoute } from '@tanstack/react-router'

import { requireWorkspaces } from '../../guards.ts'
import { i18n } from '../../i18n.ts'
import { pageHead } from '../../utils/pageHead.ts'

export const Route = createFileRoute('/workspaces/new')({
  // Authenticates; the list may be empty, which is exactly who lands here.
  beforeLoad: async ({ context, location }) => {
    await requireWorkspaces(context.queryClient, location.href)
  },
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.createWorkspace.title),
    ),
})

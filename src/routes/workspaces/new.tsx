import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { getSiteNewWorkspaceGetQueryOptions } from '../../generated/site-orval/site-user/site-user.ts'
import { requireWorkspaces } from '../../guards.ts'
import { i18n } from '../../i18n.ts'
import { pageHead } from '../../utils/pageHead.ts'
import { preload } from '../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/new')({
  // The Organization chosen beforehand: the page of its Workspaces links here with it.
  validateSearch: z.object({ organization: z.coerce.string().optional().catch(undefined) }),
  // Authenticates; the list may be empty, which is exactly who lands here.
  beforeLoad: async ({ context, location }) => {
    await requireWorkspaces(context.queryClient, location.href)
  },
  loader: async ({ context }) => preload(context.queryClient, getSiteNewWorkspaceGetQueryOptions()),
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.createWorkspace.title),
    ),
})

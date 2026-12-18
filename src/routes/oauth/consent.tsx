import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { requireWorkspaces } from '../../guards.ts'
import { i18n } from '../../i18n.ts'
import { pageHead } from '../../utils/pageHead.ts'

export const Route = createFileRoute('/oauth/consent')({
  // /oauth/authorize (Go) redirects the browser here with the MCP client's authorization
  // request. Signed-out users sign in first and come back.
  validateSearch: z.object({
    client_id: z.string().optional().catch(undefined),
    redirect_uri: z.string().optional().catch(undefined),
    code_challenge: z.string().optional().catch(undefined),
    state: z.string().optional().catch(undefined),
    scope: z.string().optional().catch(undefined),
  }),
  beforeLoad: async ({ context, location }) => {
    await requireWorkspaces(context.queryClient, location.href)
  },
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.pageTitles.oauth),
    ),
})

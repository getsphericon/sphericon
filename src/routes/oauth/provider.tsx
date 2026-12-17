import { createFileRoute } from '@tanstack/react-router'

import { requireWorkspaces } from '../../guards.ts'

export const Route = createFileRoute('/oauth/provider')({
  beforeLoad: async ({ context, location }) => {
    await requireWorkspaces(context.queryClient, location.href)
  },
})

import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

export const Route = createFileRoute(
  '/workspaces/$workspaceId/settings/data-sources/platforms/$platform',
)({
  validateSearch: z.object({ inputId: z.string().optional().catch(undefined) }),
})

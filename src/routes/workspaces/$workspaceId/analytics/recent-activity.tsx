import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

export const Route = createFileRoute('/workspaces/$workspaceId/analytics/recent-activity')({
  validateSearch: z.object({ day: z.iso.date().optional().catch(undefined) }),
})

// PROTOTYPE — throwaway (getsphericon/sphericon#3047).
import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

export const Route = createFileRoute('/workspaces/$workspaceId/prototype/site-broadcast')({
  validateSearch: z.object({
    variant: z.enum(['A', 'B', 'C']).optional().catch(undefined),
    scenario: z.enum(['blank', 'offer', 'announcement', 'long']).optional().catch(undefined),
  }),
})

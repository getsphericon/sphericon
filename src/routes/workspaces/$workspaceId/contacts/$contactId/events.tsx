import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { pageParam } from '../../../../../searchSchemas.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/contacts/$contactId/events')({
  validateSearch: z.object({ page: pageParam, machine: z.boolean().optional().catch(undefined) }),
})

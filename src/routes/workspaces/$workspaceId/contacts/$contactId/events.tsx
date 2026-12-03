import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import { pageParam, PAGED_DEFAULTS } from '../../../../../searchSchemas.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/contacts/$contactId/events')({
  validateSearch: z.object({ page: pageParam, machine: z.boolean().default(false).catch(false) }),
  search: { middlewares: [stripSearchParams({ ...PAGED_DEFAULTS, machine: false })] },
})

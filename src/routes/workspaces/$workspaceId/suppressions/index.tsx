import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { pagedSearch } from '../../../../searchSchemas.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/suppressions/')({
  validateSearch: pagedSearch.extend({ lifted: z.boolean().optional().catch(undefined) }),
})

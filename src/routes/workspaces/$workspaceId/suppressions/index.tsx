import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { listTextSearch, pagedSearch } from '../../../../searchSchemas.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/suppressions/')({
  validateSearch: pagedSearch
    .extend(listTextSearch.shape)
    .extend({ lifted: z.boolean().optional().catch(undefined) }),
})

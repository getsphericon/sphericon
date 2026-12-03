import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import { listTextSearch, pagedSearch, PAGED_DEFAULTS } from '../../../../searchSchemas.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/suppressions/')({
  validateSearch: pagedSearch
    .extend(listTextSearch.shape)
    .extend({ lifted: z.boolean().default(false).catch(false) }),
  search: { middlewares: [stripSearchParams({ ...PAGED_DEFAULTS, lifted: false })] },
})

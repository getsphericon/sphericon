import { createFileRoute } from '@tanstack/react-router'

import { listTextSearch, pagedSearch } from '../../../../searchSchemas.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/templates/')({
  validateSearch: pagedSearch.extend(listTextSearch.shape),
})

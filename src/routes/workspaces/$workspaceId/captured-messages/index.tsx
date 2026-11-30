import { createFileRoute } from '@tanstack/react-router'

import { listTextSearch, pagedSearch } from '../../../../searchSchemas.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/captured-messages/')({
  validateSearch: pagedSearch.extend(listTextSearch.shape),
})

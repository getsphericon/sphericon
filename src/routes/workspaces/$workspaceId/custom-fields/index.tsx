import { createFileRoute } from '@tanstack/react-router'

import { listTextSearch } from '../../../../searchSchemas.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/custom-fields/')({
  validateSearch: listTextSearch,
})

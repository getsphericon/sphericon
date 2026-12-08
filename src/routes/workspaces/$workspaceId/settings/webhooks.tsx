import { createFileRoute, stripSearchParams } from '@tanstack/react-router'

import { pagedSearch, listTextSearch, PAGED_DEFAULTS } from '../../../../searchSchemas.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/settings/webhooks')({
  validateSearch: pagedSearch.extend(listTextSearch.shape),
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
})

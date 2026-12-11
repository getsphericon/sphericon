import { createFileRoute } from '@tanstack/react-router'

import { inboundSearch } from '../../../../searchSchemas.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/settings/email')({
  validateSearch: inboundSearch,
})

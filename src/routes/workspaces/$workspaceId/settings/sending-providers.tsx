import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { inboundSearch } from '../../../../searchSchemas.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/settings/sending-providers')({
  validateSearch: inboundSearch.extend({
    sender: z.coerce.string().optional().catch(undefined),
    credentials: z.coerce.string().optional().catch(undefined),
  }),
})

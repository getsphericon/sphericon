import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { zIntegrationChannel } from '../../../../generated/site/zod.gen.ts'
import { inboundSearch } from '../../../../searchSchemas.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/settings/sending-providers')({
  validateSearch: inboundSearch.extend({
    sender: z.coerce.string().optional().catch(undefined),
    credentials: z.coerce.string().optional().catch(undefined),
    setup: zIntegrationChannel.optional().catch(undefined),
  }),
})

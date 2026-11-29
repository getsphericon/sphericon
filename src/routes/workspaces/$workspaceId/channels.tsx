import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { zIntegrationChannel } from '../../../generated/site/zod.gen.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/channels')({
  validateSearch: z.object({ channel: zIntegrationChannel.optional().catch(undefined) }),
})

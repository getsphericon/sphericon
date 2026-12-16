import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { zIntegrationChannel } from '../generated/site/zod.gen.ts'
import { httpUrlParam } from '../searchSchemas.ts'

export const Route = createFileRoute('/unsubscribed')({
  validateSearch: z.object({
    all: httpUrlParam,
    channel: zIntegrationChannel.optional().catch(undefined),
    // The name of the Topic the person left, when the link was a Topic's (ADR 0276).
    topic: z.string().optional().catch(undefined),
  }),
})

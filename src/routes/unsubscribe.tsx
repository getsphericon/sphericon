import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { zIntegrationChannel } from '../generated/site/zod.gen.ts'
import { httpUrlParam } from '../searchSchemas.ts'

export const Route = createFileRoute('/unsubscribe')({
  // The GET /e/u/{token} endpoint redirects here (RFC 8058 / ADR 0012, GET records nothing).
  // `all` is the optional "unsubscribe from everything" escalation URL; `channel` the Channel the
  // link came on, which the page's words follow (email when absent).
  validateSearch: z.object({
    token: z.string(),
    all: httpUrlParam,
    channel: zIntegrationChannel.optional().catch(undefined),
    // The name of the Topic the link leaves, when it is a Topic's (ADR 0276).
    topic: z.string().optional().catch(undefined),
    // The link is a test link: the page says nothing was changed (ADR 0256).
    test: z.boolean().optional().catch(undefined),
  }),
})

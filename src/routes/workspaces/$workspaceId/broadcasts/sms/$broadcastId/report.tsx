import { createFileRoute } from '@tanstack/react-router'

import { siteSmsBroadcastsGetOptions } from '../../../../../../generated/site/@tanstack/react-query.gen.ts'
import { preloadFound } from '../../../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/broadcasts/sms/$broadcastId/report')(
  {
    // Read on SMS: a Broadcast of another Channel, or none, is the not-found page (ADR 0210).
    loader: async ({ context, params }) => {
      await preloadFound(
        context.queryClient,
        siteSmsBroadcastsGetOptions({
          path: { workspaceId: params.workspaceId, id: params.broadcastId },
        }),
      )
    },
  },
)

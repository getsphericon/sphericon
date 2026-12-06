import { createFileRoute } from '@tanstack/react-router'

import { siteEmailBroadcastsGetOptions } from '../../../../../../generated/site/@tanstack/react-query.gen.ts'
import { preloadFound } from '../../../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/broadcasts/email/$broadcastId/edit')(
  {
    // Read on email: a Broadcast of another Channel, or none, is the not-found page (ADR 0210).
    loader: async ({ context, params }) => {
      await preloadFound(
        context.queryClient,
        siteEmailBroadcastsGetOptions({
          path: { workspaceId: params.workspaceId, id: params.broadcastId },
        }),
      )
    },
  },
)

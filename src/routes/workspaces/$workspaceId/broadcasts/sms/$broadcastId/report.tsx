import { createFileRoute } from '@tanstack/react-router'

import { siteSmsBroadcastsGetOptions } from '../../../../../../generated/site/@tanstack/react-query.gen.ts'
import { i18n } from '../../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../../utils/pageHead.ts'
import { preloadFound } from '../../../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/broadcasts/sms/$broadcastId/report')(
  {
    // Read on SMS: a Broadcast of another Channel, or none, is the not-found page (ADR 0210).
    loader: async ({ context, params }) => {
      await preloadFound(
        context.queryClient,
        siteSmsBroadcastsGetOptions({
          path: { workspaceId: params.workspaceId, broadcastId: params.broadcastId },
        }),
      )
    },
    head: (context) =>
      workspacePageHead(
        context,
        i18n.t(($) => $.pageTitles.broadcastReport),
      ),
  },
)

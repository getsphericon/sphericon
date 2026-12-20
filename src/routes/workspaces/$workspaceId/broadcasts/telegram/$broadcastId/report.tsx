import { createFileRoute } from '@tanstack/react-router'

import { siteTelegramBroadcastsGetOptions } from '../../../../../../generated/site/@tanstack/react-query.gen.ts'
import { i18n } from '../../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../../utils/pageHead.ts'
import { preloadFound } from '../../../../../../utils/preload.ts'

export const Route = createFileRoute(
  '/workspaces/$workspaceId/broadcasts/telegram/$broadcastId/report',
)({
  // Read on Telegram: a Broadcast of another Channel, or none, is the not-found page (ADR 0210).
  loader: async ({ context, params }) => {
    await preloadFound(
      context.queryClient,
      siteTelegramBroadcastsGetOptions({
        path: { workspaceId: params.workspaceId, broadcastId: params.broadcastId },
      }),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.pageTitles.broadcastReport),
    ),
})

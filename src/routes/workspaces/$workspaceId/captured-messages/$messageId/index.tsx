import { createFileRoute } from '@tanstack/react-router'

import { getSiteCapturedMessagesGetQueryOptions } from '../../../../../generated/site-orval/site-captured-messages/site-captured-messages.ts'
import { i18n } from '../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../utils/pageHead.ts'
import { preload } from '../../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/captured-messages/$messageId/')({
  // Fetched while the link is hovered; a failure is left to the page, which shows it inline.
  loader: async ({ context, params }) => {
    await preload(
      context.queryClient,
      getSiteCapturedMessagesGetQueryOptions(params.workspaceId, params.messageId),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.pageTitles.capturedMessage),
    ),
})

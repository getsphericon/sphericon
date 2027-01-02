import { createFileRoute } from '@tanstack/react-router'

import { getSiteWhatsAppBroadcastSeriesGetQueryOptions } from '../../../../../generated/site-orval/site-broadcast-series/site-broadcast-series.ts'
import { i18n } from '../../../../../i18n.ts'
import { workspacePageHead } from '../../../../../utils/pageHead.ts'
import { preloadFound } from '../../../../../utils/preload.ts'

export const Route = createFileRoute(
  '/workspaces/$workspaceId/whatsapp-broadcast-series/$broadcastSeriesId/edit',
)({
  // Read on WhatsApp: a series of another Channel, or none, is the not-found page (ADR 0210).
  loader: async ({ context, params }) => {
    await preloadFound(
      context.queryClient,
      getSiteWhatsAppBroadcastSeriesGetQueryOptions(params.workspaceId, params.broadcastSeriesId),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.broadcastSeries.editTitle),
    ),
})

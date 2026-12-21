import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import {
  EntityId as zEntityId,
  SiteTrackingCall as zSiteTrackingCall,
  SiteTrackingOutcome as zSiteTrackingOutcome,
} from '../../../generated/site-orval/forms.ts'
import { getSiteLiveEventsListQueryOptions } from '../../../generated/site-orval/live-events/live-events.ts'
import { i18n } from '../../../i18n.ts'
import { pageParam, PAGED_DEFAULTS } from '../../../searchSchemas.ts'
import { liveEventsListParams } from '../../../utils/listParams.ts'
import { workspacePageHead } from '../../../utils/pageHead.ts'
import { preload } from '../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/live-events')({
  validateSearch: z.object({
    source: z.string().optional(),
    inputId: zEntityId.optional(),
    call: zSiteTrackingCall.optional(),
    outcome: zSiteTrackingOutcome.optional(),
    action: z.string().optional(),
    identifier: z.string().optional(),
    page: pageParam,
  }),
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  // The page's list, loaded before the page shows it.
  loader: async ({ context, params, deps }) => {
    await preload(
      context.queryClient,
      getSiteLiveEventsListQueryOptions(params.workspaceId, liveEventsListParams(deps)),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.liveEvents.title),
    ),
})

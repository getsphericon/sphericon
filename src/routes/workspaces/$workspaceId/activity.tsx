import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import { getSiteEventsListQueryOptions } from '../../../generated/site-orval/site-events/site-events.ts'
import { i18n } from '../../../i18n.ts'
import { instantParam, pageParam, PAGED_DEFAULTS } from '../../../searchSchemas.ts'
import { eventsListParams } from '../../../utils/listParams.ts'
import { workspacePageHead } from '../../../utils/pageHead.ts'
import { preload } from '../../../utils/preload.ts'

// The feed's filters and page, so a filtered feed is linkable: the Events report links to an
// action's raw rows, and a send's report links its unsubscribe count to the action's rows of the
// Broadcast or the Automation.
export const Route = createFileRoute('/workspaces/$workspaceId/activity')({
  validateSearch: z.object({
    action: z.string().optional().catch(undefined),
    broadcastId: z.coerce.string().optional().catch(undefined),
    automationId: z.coerce.string().optional().catch(undefined),
    occurredAfter: instantParam,
    occurredBefore: instantParam,
    page: pageParam,
  }),
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  // The page's list, loaded before the page shows it: a new page or filter keeps the page on screen
  // until its list is in.
  loader: async ({ context, params, deps }) => {
    await preload(
      context.queryClient,
      getSiteEventsListQueryOptions(params.workspaceId, eventsListParams(deps)),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.pageTabs.eventsFeedTitle),
    ),
})

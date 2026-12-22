import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import {
  BroadcastChannel as zBroadcastChannel,
  BroadcastSendState as zBroadcastSendState,
} from '../../../generated/site-orval/forms.ts'
import { getSiteBroadcastsListQueryOptions } from '../../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { i18n } from '../../../i18n.ts'
import { archivableSearch, PAGED_DEFAULTS, listTextSearch } from '../../../searchSchemas.ts'
import { broadcastsListParams } from '../../../utils/listParams.ts'
import { workspacePageHead } from '../../../utils/pageHead.ts'
import { preload } from '../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/broadcasts')({
  // The grid state of the list, the list's query as it is, so it is linkable. Absent is the kept
  // list of every Channel and status.
  validateSearch: archivableSearch.extend(listTextSearch.shape).extend({
    channel: z.array(zBroadcastChannel).optional().catch(undefined),
    sendState: z.array(zBroadcastSendState).optional().catch(undefined),
  }),
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  // The page's list, loaded before the page shows it: a new search keeps the page on screen until
  // its list is in.
  loader: async ({ context, params, deps }) => {
    await preload(
      context.queryClient,
      getSiteBroadcastsListQueryOptions(params.workspaceId, broadcastsListParams(deps)),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.nav.broadcasts),
    ),
})

import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import {
  ChannelStateChannel as zChannelStateChannel,
  MessageDeliveryState as zMessageDeliveryState,
  MessageKind as zMessageKind,
} from '../../../../generated/site-orval/forms.ts'
import { getSiteMessagesListQueryOptions } from '../../../../generated/site-orval/site-messages/site-messages.ts'
import { i18n } from '../../../../i18n.ts'
import {
  instantParam,
  listTextSearch,
  pagedSearch,
  PAGED_DEFAULTS,
} from '../../../../searchSchemas.ts'
import { messagesListParams } from '../../../../utils/listParams.ts'
import { workspacePageHead } from '../../../../utils/pageHead.ts'
import { preload } from '../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/messages/')({
  // The grid state of the list, its query as it is.
  validateSearch: pagedSearch.extend(listTextSearch.shape).extend({
    kind: z.array(zMessageKind).optional().catch(undefined),
    channel: z.array(zChannelStateChannel).optional().catch(undefined),
    deliveryState: z.array(zMessageDeliveryState).optional().catch(undefined),
    createdAfter: instantParam,
    createdBefore: instantParam,
  }),
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  // The page's list, loaded before the page shows it: a new search keeps the page on screen until
  // its list is in.
  loader: async ({ context, params, deps }) => {
    await preload(
      context.queryClient,
      getSiteMessagesListQueryOptions(params.workspaceId, messagesListParams(deps)),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.nav.messages),
    ),
})

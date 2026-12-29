import { createFileRoute, stripSearchParams } from '@tanstack/react-router'

import { getSiteMessagesListQueryOptions } from '../../../../generated/site-orval/site-messages/site-messages.ts'
import { i18n } from '../../../../i18n.ts'
import { listTextSearch, messagesSearch, PAGED_DEFAULTS } from '../../../../searchSchemas.ts'
import { messagesListParams } from '../../../../utils/listParams.ts'
import { workspacePageHead } from '../../../../utils/pageHead.ts'
import { preload } from '../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/messages/')({
  // The grid state of the list, its query as it is.
  validateSearch: messagesSearch.extend(listTextSearch.shape),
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

import { createFileRoute, stripSearchParams } from '@tanstack/react-router'

import { getSiteMessagesListQueryOptions } from '../../../../../generated/site-orval/site-messages/site-messages.ts'
import { i18n } from '../../../../../i18n.ts'
import { messagesSearch, PAGED_DEFAULTS } from '../../../../../searchSchemas.ts'
import { contactMessagesListParams } from '../../../../../utils/listParams.ts'
import { workspacePageHead } from '../../../../../utils/pageHead.ts'
import { preload } from '../../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/contacts_/$contactId/messages')({
  validateSearch: messagesSearch,
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  // The page's list, loaded before the page shows it.
  loader: async ({ context, params, deps }) => {
    await preload(
      context.queryClient,
      getSiteMessagesListQueryOptions(
        params.workspaceId,
        contactMessagesListParams(params.contactId, deps),
      ),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.messages.title),
    ),
})

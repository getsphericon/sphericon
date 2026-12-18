import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import { i18n } from '../../../../../i18n.ts'
import { pageParam, PAGED_DEFAULTS } from '../../../../../searchSchemas.ts'
import { contactEventsListQuery } from '../../../../../utils/listQueries.ts'
import { workspacePageHead } from '../../../../../utils/pageHead.ts'
import { preload } from '../../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/contacts/$contactId/events')({
  validateSearch: z.object({ page: pageParam, machine: z.boolean().default(false).catch(false) }),
  search: { middlewares: [stripSearchParams({ ...PAGED_DEFAULTS, machine: false })] },
  loaderDeps: ({ search }) => search,
  // The page's list, loaded before the page shows it.
  loader: async ({ context, params, deps }) => {
    await preload(
      context.queryClient,
      contactEventsListQuery(params.workspaceId, params.contactId, deps),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.contacts.eventsTitle),
    ),
})

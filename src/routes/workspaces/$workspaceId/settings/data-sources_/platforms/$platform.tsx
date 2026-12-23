import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import { EntityId as zEntityId } from '../../../../../../generated/site-orval/forms.ts'
import { getSiteConnectionsListBusinessEventDeliveriesQueryOptions } from '../../../../../../generated/site-orval/site-connections/site-connections.ts'
import { i18n } from '../../../../../../i18n.ts'
import { PAGED_DEFAULTS, pagedSearch } from '../../../../../../searchSchemas.ts'
import { businessEventDeliveriesListParams } from '../../../../../../utils/listParams.ts'
import { workspacePageHead } from '../../../../../../utils/pageHead.ts'
import { preload } from '../../../../../../utils/preload.ts'

export const Route = createFileRoute(
  '/workspaces/$workspaceId/settings/data-sources_/platforms/$platform',
)({
  // The page is the page of the open store connection's order events.
  validateSearch: z.object({
    inputId: zEntityId.optional(),
    connectionId: zEntityId.optional(),
    ...pagedSearch.shape,
  }),
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => ({ connectionId: search.connectionId, page: search.page }),
  loader: async ({ context, params, deps }) => {
    if (deps.connectionId !== undefined) {
      await preload(
        context.queryClient,
        getSiteConnectionsListBusinessEventDeliveriesQueryOptions(
          params.workspaceId,
          deps.connectionId,
          businessEventDeliveriesListParams(deps.page),
        ),
      )
    }
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.settings.eventSources.pageTitle),
    ),
})

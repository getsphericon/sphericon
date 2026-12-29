import { createFileRoute, stripSearchParams } from '@tanstack/react-router'

import { getSiteConnectionsListBusinessEventDeliveriesQueryOptions } from '../../../../../../../../generated/site-orval/site-connections/site-connections.ts'
import { i18n } from '../../../../../../../../i18n.ts'
import { PAGED_DEFAULTS, pagedSearch } from '../../../../../../../../searchSchemas.ts'
import { businessEventDeliveriesListParams } from '../../../../../../../../utils/listParams.ts'
import { workspacePageHead } from '../../../../../../../../utils/pageHead.ts'
import { preload } from '../../../../../../../../utils/preload.ts'

export const Route = createFileRoute(
  '/workspaces/$workspaceId/settings/data-sources_/platforms/$platform/connections/$connectionId',
)({
  // The page is the page of the store connection's order events.
  validateSearch: pagedSearch,
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => ({ page: search.page }),
  loader: async ({ context, params, deps }) =>
    preload(
      context.queryClient,
      getSiteConnectionsListBusinessEventDeliveriesQueryOptions(
        params.workspaceId,
        params.connectionId,
        businessEventDeliveriesListParams(deps.page),
      ),
    ),
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.settings.eventSources.pageTitle),
    ),
})

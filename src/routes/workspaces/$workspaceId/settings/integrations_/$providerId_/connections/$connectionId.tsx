import { createFileRoute, notFound, stripSearchParams } from '@tanstack/react-router'

import { EntityId as zEntityId } from '../../../../../../../generated/site-orval/forms.ts'
import {
  getSiteConnectionsGetQueryOptions,
  getSiteConnectionsListBusinessEventDeliveriesQueryOptions,
} from '../../../../../../../generated/site-orval/site-connections/site-connections.ts'
import { i18n } from '../../../../../../../i18n.ts'
import { PAGED_DEFAULTS, pagedSearch } from '../../../../../../../searchSchemas.ts'
import { businessEventDeliveriesListParams } from '../../../../../../../utils/listParams.ts'
import { workspacePageHead } from '../../../../../../../utils/pageHead.ts'
import { preload, preloadFound } from '../../../../../../../utils/preload.ts'

// A Connection of another Workspace, or one that is gone, is not found: the page is its address.
export const Route = createFileRoute(
  '/workspaces/$workspaceId/settings/integrations_/$providerId_/connections/$connectionId',
)({
  // `page` is the page of the deliveries the Connection received.
  validateSearch: pagedSearch,
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => ({ page: search.page }),
  loader: async ({ context: { queryClient }, params: { workspaceId, connectionId }, deps }) => {
    if (!zEntityId.safeParse(connectionId).success) {
      throw notFound()
    }
    await Promise.all([
      preloadFound(queryClient, getSiteConnectionsGetQueryOptions(workspaceId, connectionId)),
      preload(
        queryClient,
        getSiteConnectionsListBusinessEventDeliveriesQueryOptions(
          workspaceId,
          connectionId,
          businessEventDeliveriesListParams(deps.page),
        ),
      ),
    ])
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.settings.store.connectionSettings),
    ),
})

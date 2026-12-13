import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import { zSiteTransactionalEmailDeliveryState } from '../../../../generated/site/zod.gen.ts'
import { listTextSearch, pagedSearch, PAGED_DEFAULTS } from '../../../../searchSchemas.ts'
import { transactionalEmailsListQuery } from '../../../../utils/listQueries.ts'
import { preload } from '../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/transactional-emails/')({
  // The grid state of the list, its query as it is.
  validateSearch: pagedSearch.extend(listTextSearch.shape).extend({
    deliveryState: z.array(zSiteTransactionalEmailDeliveryState).optional().catch(undefined),
  }),
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  // The page's list, loaded before the page shows it: a new search keeps the page on screen until
  // its list is in.
  loader: async ({ context, params, deps }) => {
    await preload(context.queryClient, transactionalEmailsListQuery(params.workspaceId, deps))
  },
})

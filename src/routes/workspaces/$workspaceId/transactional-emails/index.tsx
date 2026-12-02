import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { zSiteTransactionalEmailStatus } from '../../../../generated/site/zod.gen.ts'
import { pagedSearch } from '../../../../searchSchemas.ts'
import { transactionalEmailsListQuery } from '../../../../utils/listQueries.ts'
import { preload } from '../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/transactional-emails/')({
  validateSearch: pagedSearch.extend({
    destination: z.coerce.string().optional().catch(undefined),
    status: zSiteTransactionalEmailStatus.optional().catch(undefined),
  }),
  loaderDeps: ({ search }) => search,
  // The page's list, loaded before the page shows it: a new search keeps the page on screen until
  // its list is in.
  loader: async ({ context, params, deps }) => {
    await preload(context.queryClient, transactionalEmailsListQuery(params.workspaceId, deps))
  },
})

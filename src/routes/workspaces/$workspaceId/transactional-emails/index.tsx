import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import { SiteTransactionalEmailDeliveryState as zSiteTransactionalEmailDeliveryState } from '../../../../generated/site-orval/forms.ts'
import { getSiteTransactionalEmailsListQueryOptions } from '../../../../generated/site-orval/site-transactional-emails/site-transactional-emails.ts'
import { i18n } from '../../../../i18n.ts'
import { listTextSearch, pagedSearch, PAGED_DEFAULTS } from '../../../../searchSchemas.ts'
import { transactionalEmailsListParams } from '../../../../utils/listParams.ts'
import { workspacePageHead } from '../../../../utils/pageHead.ts'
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
    await preload(
      context.queryClient,
      getSiteTransactionalEmailsListQueryOptions(
        params.workspaceId,
        transactionalEmailsListParams(deps),
      ),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.nav.transactionalEmails),
    ),
})

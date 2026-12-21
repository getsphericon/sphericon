import { createFileRoute, stripSearchParams } from '@tanstack/react-router'

import { getSiteSendingDomainsListQueryOptions } from '../../../../generated/site-orval/site-sending-domains/site-sending-domains.ts'
import { i18n } from '../../../../i18n.ts'
import { pagedSearch, listTextSearch, PAGED_DEFAULTS } from '../../../../searchSchemas.ts'
import { sendingDomainsListParams } from '../../../../utils/listParams.ts'
import { workspacePageHead } from '../../../../utils/pageHead.ts'
import { preload } from '../../../../utils/preload.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/settings/domains')({
  validateSearch: pagedSearch.extend(listTextSearch.shape),
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  // The page's list, loaded before the page shows it: a new page or search keeps the page on screen
  // until its list is in.
  loader: async ({ context, params, deps }) => {
    await preload(
      context.queryClient,
      getSiteSendingDomainsListQueryOptions(params.workspaceId, sendingDomainsListParams(deps)),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.settings.nav.domains),
    ),
})

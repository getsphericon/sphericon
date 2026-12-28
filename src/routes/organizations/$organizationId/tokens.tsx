import { createFileRoute } from '@tanstack/react-router'

import { getSiteOrganizationTokensListQueryOptions } from '../../../generated/site-orval/site-organizations/site-organizations.ts'
import { i18n } from '../../../i18n.ts'
import { pageHead } from '../../../utils/pageHead.ts'
import { preload } from '../../../utils/preload.ts'

export const Route = createFileRoute('/organizations/$organizationId/tokens')({
  loader: async ({ context, params }) =>
    preload(context.queryClient, getSiteOrganizationTokensListQueryOptions(params.organizationId)),
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.organization.tokens.title),
      context.match.context.organization.name,
    ),
})

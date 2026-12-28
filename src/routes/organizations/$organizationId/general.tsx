import { createFileRoute } from '@tanstack/react-router'

import { getSiteOrganizationsGetQueryOptions } from '../../../generated/site-orval/site-organizations/site-organizations.ts'
import { i18n } from '../../../i18n.ts'
import { pageHead } from '../../../utils/pageHead.ts'
import { preload } from '../../../utils/preload.ts'

export const Route = createFileRoute('/organizations/$organizationId/general')({
  loader: async ({ context, params }) =>
    preload(context.queryClient, getSiteOrganizationsGetQueryOptions(params.organizationId)),
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.settings.nav.general),
      context.match.context.organization.name,
    ),
})

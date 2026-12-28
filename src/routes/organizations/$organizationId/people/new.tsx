import { createFileRoute } from '@tanstack/react-router'

import { getSiteOrganizationWorkspacesListQueryOptions } from '../../../../generated/site-orval/site-organizations/site-organizations.ts'
import { i18n } from '../../../../i18n.ts'
import { pageHead } from '../../../../utils/pageHead.ts'
import { preload } from '../../../../utils/preload.ts'

export const Route = createFileRoute('/organizations/$organizationId/people/new')({
  loader: async ({ context, params }) =>
    preload(
      context.queryClient,
      getSiteOrganizationWorkspacesListQueryOptions(params.organizationId),
    ),
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.organization.people.invite),
      context.match.context.organization.name,
    ),
})

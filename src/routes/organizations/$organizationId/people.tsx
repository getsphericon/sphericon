import { createFileRoute, stripSearchParams } from '@tanstack/react-router'

import { getSiteOrganizationPeopleListQueryOptions } from '../../../generated/site-orval/site-organization-people/site-organization-people.ts'
import { i18n } from '../../../i18n.ts'
import { listTextSearch, pagedSearch, PAGED_DEFAULTS } from '../../../searchSchemas.ts'
import { organizationPeopleListParams } from '../../../utils/listParams.ts'
import { pageHead } from '../../../utils/pageHead.ts'
import { preload } from '../../../utils/preload.ts'

export const Route = createFileRoute('/organizations/$organizationId/people')({
  validateSearch: pagedSearch.extend(listTextSearch.shape),
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  loader: async ({ context, params, deps }) => {
    await preload(
      context.queryClient,
      getSiteOrganizationPeopleListQueryOptions(
        params.organizationId,
        organizationPeopleListParams(deps),
      ),
    )
  },
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.nav.people),
      context.match.context.organization.name,
    ),
})

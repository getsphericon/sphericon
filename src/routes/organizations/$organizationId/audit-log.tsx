import { createFileRoute, stripSearchParams } from '@tanstack/react-router'

import { getSiteOrganizationAuditListQueryOptions } from '../../../generated/site-orval/site-organization-audit/site-organization-audit.ts'
import { i18n } from '../../../i18n.ts'
import { PAGED_DEFAULTS, pagedSearch } from '../../../searchSchemas.ts'
import { organizationAuditFilterSchema } from '../../../utils/auditFilter.ts'
import { organizationAuditListParams } from '../../../utils/listParams.ts'
import { pageHead } from '../../../utils/pageHead.ts'
import { preload } from '../../../utils/preload.ts'
import { profileTimeZone } from '../../../utils/profileTimeZone.ts'

export const Route = createFileRoute('/organizations/$organizationId/audit-log')({
  // The log's filter and its page.
  validateSearch: organizationAuditFilterSchema.extend(pagedSearch.shape),
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  // The page of the log, loaded before the page shows it; a refusal (no license, no Organization
  // Owner role) is left to the page, which shows no log.
  loader: async ({ context, params, deps: { page, ...filter } }) => {
    await preload(
      context.queryClient,
      getSiteOrganizationAuditListQueryOptions(
        params.organizationId,
        organizationAuditListParams(filter, page, profileTimeZone(context.queryClient)),
      ),
    )
  },
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.settings.nav.auditLog),
      context.match.context.organization.name,
    ),
})

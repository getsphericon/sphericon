import { createFileRoute, stripSearchParams } from '@tanstack/react-router'

import { getSiteAuditListQueryOptions } from '../../../../generated/site-orval/site-audit/site-audit.ts'
import { i18n } from '../../../../i18n.ts'
import { PAGED_DEFAULTS, pagedSearch } from '../../../../searchSchemas.ts'
import { auditFilterSchema } from '../../../../utils/auditFilter.ts'
import { auditListParams } from '../../../../utils/listParams.ts'
import { workspacePageHead } from '../../../../utils/pageHead.ts'
import { preload } from '../../../../utils/preload.ts'
import { profileTimeZone } from '../../../../utils/profileTimeZone.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/settings/audit-log')({
  // The Audit log filter, so a Change history link opens the log pre-filtered, and its page.
  validateSearch: auditFilterSchema.extend(pagedSearch.shape),
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  // The page of the log, loaded before the page shows it; a refusal (no license, no permission) is
  // left to the page, which shows the section as not offered.
  loader: async ({ context, params, deps: { page, ...filter } }) => {
    await preload(
      context.queryClient,
      getSiteAuditListQueryOptions(
        params.workspaceId,
        auditListParams(filter, page, profileTimeZone(context.queryClient)),
      ),
    )
  },
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.settings.nav.auditLog),
    ),
})

import { createFileRoute } from '@tanstack/react-router'

import { i18n } from '../../../../i18n.ts'
import { auditFilterSchema } from '../../../../utils/auditFilter.ts'
import { workspacePageHead } from '../../../../utils/pageHead.ts'

export const Route = createFileRoute('/workspaces/$workspaceId/settings/audit-log')({
  // The Audit log filter, so a Change history link opens the log pre-filtered.
  validateSearch: auditFilterSchema,
  head: (context) =>
    workspacePageHead(
      context,
      i18n.t(($) => $.settings.nav.auditLog),
    ),
})

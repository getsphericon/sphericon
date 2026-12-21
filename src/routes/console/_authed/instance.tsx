import { createFileRoute, stripSearchParams } from '@tanstack/react-router'

import { InstanceAuditAction as zInstanceAuditAction } from '../../../generated/staff-orval/forms.ts'
import { StaffPermission } from '../../../generated/staff-orval/models.ts'
import { i18n } from '../../../i18n.ts'
import { PAGED_DEFAULTS, pagedSearch } from '../../../searchSchemas.ts'
import { pageHead } from '../../../utils/pageHead.ts'
import { preload } from '../../../utils/preload.ts'
import { staffAuditParams } from '../../../utils/staffAuditParams.ts'

export const Route = createFileRoute('/console/_authed/instance')({
  // The page of the Instance audit log and the action it is narrowed to, so each is linkable.
  validateSearch: pagedSearch.extend({ action: zInstanceAuditAction.optional().catch(undefined) }),
  search: { middlewares: [stripSearchParams(PAGED_DEFAULTS)] },
  loaderDeps: ({ search }) => search,
  // The page of the log, loaded before the page shows it, for a Staff member who may read it. The
  // Staff client is imported here, as in the console's guard, so it stays out of the app's entry
  // chunk.
  loader: async ({ context, deps }) => {
    if (!context.staff.permissions.includes(StaffPermission.instance_audit_logread)) {
      return
    }
    const { getStaffInstanceListAuditEntriesQueryOptions } =
      await import('../../../generated/staff-orval/staffmember-instance/staffmember-instance.ts')
    await preload(
      context.queryClient,
      getStaffInstanceListAuditEntriesQueryOptions(staffAuditParams(deps)),
    )
  },
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.console.instance.title),
    ),
})

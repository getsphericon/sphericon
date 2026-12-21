import { createFileRoute, stripSearchParams } from '@tanstack/react-router'
import { z } from 'zod'

import { StaffPermission } from '../../../../generated/staff-orval/models.ts'
import { AuditAction as zAuditAction } from '../../../../generated/staffee-orval/forms.ts'
import { i18n } from '../../../../i18n.ts'
import { PAGED_DEFAULTS, pagedSearch } from '../../../../searchSchemas.ts'
import { pageHead } from '../../../../utils/pageHead.ts'
import { preload } from '../../../../utils/preload.ts'
import { staffAuditParams } from '../../../../utils/staffAuditParams.ts'

// The tab the Workspace page shows, in the route's search so that the audit log's page and filter
// are linkable.
export const TABS = ['overview', 'sending', 'abuse', 'audit'] as const
const tabParam = z.enum(TABS).default('overview').catch('overview')

export const Route = createFileRoute('/console/_authed/_enterprise/workspaces/$workspaceId')({
  // The tab, and for the audit log its page and the action it is narrowed to.
  validateSearch: pagedSearch.extend({
    tab: tabParam,
    action: zAuditAction.optional().catch(undefined),
  }),
  search: { middlewares: [stripSearchParams({ ...PAGED_DEFAULTS, tab: 'overview' })] },
  loaderDeps: ({ search }) => search,
  // Fetched while the link is hovered; a failure is left to the page, which shows it inline. The
  // Staff client is imported here, as in the console's guard, so it stays out of the app's entry
  // chunk. The audit log's page is loaded with its tab open, for a Staff member who may read it.
  loader: async ({ context, params, deps }) => {
    const { getStaffWorkspacesGetQueryOptions, getStaffWorkspaceAuditListQueryOptions } =
      await import('../../../../generated/staffee-orval/staffmember-workspaces/staffmember-workspaces.ts')
    await Promise.all([
      preload(context.queryClient, getStaffWorkspacesGetQueryOptions(params.workspaceId)),
      deps.tab === 'audit' &&
      context.staff.permissions.includes(StaffPermission.workspace_audit_logread)
        ? preload(
            context.queryClient,
            getStaffWorkspaceAuditListQueryOptions(params.workspaceId, staffAuditParams(deps)),
          )
        : undefined,
    ])
  },
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.pageTitles.workspace),
    ),
})

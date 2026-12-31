import { queryOptions } from '@tanstack/react-query'

import type { SiteWorkspaceResource } from '../generated/site-orval/models.ts'
import { getSiteWorkspacesListSuspenseQueryOptions } from '../generated/site-orval/site-workspaces/site-workspaces.ts'

// workspaceOptions reads one Workspace of the signed-in User from the Workspace list the frontend
// already holds: the list's query, whose select picks the row, so a mutation that refreshes the
// list refreshes every reader of the Workspace. undefined when the list does not hold it.
export function workspaceOptions(workspaceId: string) {
  return queryOptions({
    ...getSiteWorkspacesListSuspenseQueryOptions(),
    select: (workspaces: SiteWorkspaceResource[]) => workspaces.find((w) => w.id === workspaceId),
  })
}

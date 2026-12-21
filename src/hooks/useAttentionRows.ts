import { queryOptions, useQuery, useSuspenseQuery } from '@tanstack/react-query'

import { getSiteAttentionGetSuspenseQueryOptions } from '../generated/site-orval/site-attention/site-attention.ts'
import { attentionRows } from '../utils/attention.ts'
import type { AttentionRow } from '../utils/attention.ts'

// attentionRowsOptions reads the Workspace's Needs attention items as rows: the one read the
// navigation's badge and the page count with (ADR 0209).
const attentionRowsOptions = (workspaceId: string) =>
  queryOptions({
    ...getSiteAttentionGetSuspenseQueryOptions(workspaceId),
    select: (data) => attentionRows(data.items),
  })

// useAttentionRows reads the rows under a QueryBoundary, which shows their loading and error.
export function useAttentionRows(workspaceId: string): AttentionRow[] {
  return useSuspenseQuery(attentionRowsOptions(workspaceId)).data
}

// useAttentionCount is how many rows there are, for the navigation, and 0 while that is not known. A
// plain query rather than a boundary: the navigation stays mounted from page to page, so a read that
// failed or is still loading holds nothing back, and the next read the page or a later visit makes
// brings the count in. It is of a successful read only: TanStack Query keeps the last rows when a
// read again fails, and their count would then be stale.
export function useAttentionCount(workspaceId: string): number {
  const { data: rows, isSuccess } = useQuery(attentionRowsOptions(workspaceId))
  return isSuccess ? rows.length : 0
}

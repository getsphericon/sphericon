import { queryOptions, useSuspenseQuery } from '@tanstack/react-query'

import { siteAttentionGetOptions } from '../generated/site/@tanstack/react-query.gen.ts'
import { attentionRows } from '../utils/attention.ts'
import type { AttentionRow } from '../utils/attention.ts'

// attentionRowsOptions reads the Workspace's Needs attention items as rows: the one read the
// navigation's badge, the overview's sentence and the page count with (ADR 0209).
export const attentionRowsOptions = (workspaceId: string) =>
  queryOptions({
    ...siteAttentionGetOptions({ path: { workspaceId } }),
    select: (data) => attentionRows(data.items),
  })

// useAttentionRows reads the rows under a QueryBoundary, which shows their loading and error.
export function useAttentionRows(workspaceId: string): AttentionRow[] {
  return useSuspenseQuery(attentionRowsOptions(workspaceId)).data
}

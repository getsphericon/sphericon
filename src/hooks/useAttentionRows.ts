import { useSuspenseQuery } from '@tanstack/react-query'

import { siteAttentionGetOptions } from '../generated/site/@tanstack/react-query.gen.ts'
import { attentionRows } from '../utils/attention.ts'
import type { AttentionRow } from '../utils/attention.ts'

// useAttentionRows reads the Workspace's Needs attention items as rows, under a QueryBoundary: the
// one read the navigation's badge, the overview's sentence and the page count with (ADR 0209).
export function useAttentionRows(workspaceId: string): AttentionRow[] {
  return useSuspenseQuery({
    ...siteAttentionGetOptions({ path: { workspaceId } }),
    select: (data) => attentionRows(data.items),
  }).data
}

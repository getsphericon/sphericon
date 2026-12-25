import { Skeleton } from '@mantine/core'
import { queryOptions, useQuery } from '@tanstack/react-query'

import type { SegmentCondition } from '../../generated/site-orval/models.ts'
import {
  getSiteSegmentsPreviewQueryKey,
  siteSegmentsPreview,
} from '../../generated/site-orval/site-segments/site-segments.ts'
import { useFormat } from '../../hooks/useFormat.ts'

// How long a row waits for its count. A Condition over a long history can take longer, and a list
// is not worth it: the Segment's own page counts to the end.
const PATIENCE_MS = 10_000

// A key of its own: a count given up here is not a failed count to the Segment's page.
const countOptions = (workspaceId: string, condition: SegmentCondition) =>
  queryOptions({
    queryKey: [...getSiteSegmentsPreviewQueryKey(workspaceId, { condition }), 'list'],
    queryFn: async ({ signal }) =>
      siteSegmentsPreview(
        workspaceId,
        { condition },
        { signal: AbortSignal.any([signal, AbortSignal.timeout(PATIENCE_MS)]) },
      ),
    retry: false,
    refetchOnWindowFocus: false,
  })

// SegmentCount is how many Contacts a Segment of the list matches now. Membership is evaluated live
// and never stored, so each row asks for its own count after the list is on screen, and a row whose
// count fails or outlasts PATIENCE_MS shows a dash. Leaving the page stops the counts.
export function SegmentCount({
  workspaceId,
  condition,
}: {
  workspaceId: string
  condition: SegmentCondition
}) {
  const { formatNumber } = useFormat()
  const { data, isPending } = useQuery(countOptions(workspaceId, condition))
  if (isPending) {
    return <Skeleton height={12} width={40} ml="auto" />
  }
  return data === undefined ? '-' : formatNumber(data.count)
}

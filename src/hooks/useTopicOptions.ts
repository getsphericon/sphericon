import { useQuery } from '@tanstack/react-query'

import { siteTopicsListOptions } from '../generated/site/@tanstack/react-query.gen.ts'
import { zSiteTopicsListQuery } from '../generated/site/zod.gen.ts'
import { maxPageSize } from '../utils/bounds.ts'

// Kept Topics available to new senders (ADR 0276), as options for a select, read
// while `enabled`.
export function useTopicOptions(workspaceId: string, enabled = true) {
  const topics = useQuery({
    ...siteTopicsListOptions({
      path: { workspaceId },
      query: { pageSize: maxPageSize(zSiteTopicsListQuery) },
    }),
    enabled,
  })
  return (topics.data?.items ?? []).map(({ id, name }) => ({ value: id, label: name }))
}

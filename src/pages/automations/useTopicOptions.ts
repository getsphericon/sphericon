import { useQuery } from '@tanstack/react-query'

import { siteTopicsListOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import { zSiteTopicsListQuery } from '../../generated/site/zod.gen.ts'
import { maxPageSize } from '../../utils/bounds.ts'

// The Topics an Automation can be given: the kept ones, since an archived Topic takes no new
// sender (ADR 0276), as the options of a select.
export function useTopicOptions(workspaceId: string) {
  const topics = useQuery(
    siteTopicsListOptions({
      path: { workspaceId },
      query: { pageSize: maxPageSize(zSiteTopicsListQuery) },
    }),
  )
  return (topics.data?.items ?? []).map(({ id, name }) => ({ value: id, label: name }))
}

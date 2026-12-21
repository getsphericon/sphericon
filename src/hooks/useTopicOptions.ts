import { siteTopicsListQueryPageSizeMax } from '../generated/site-orval/forms.ts'
import { useSiteTopicsList } from '../generated/site-orval/site-topics/site-topics.ts'

// Kept Topics available to new senders (ADR 0276), as options for a select, read
// while `enabled`.
export function useTopicOptions(workspaceId: string, enabled = true) {
  const topics = useSiteTopicsList(
    workspaceId,
    { pageSize: siteTopicsListQueryPageSizeMax },
    { query: { enabled } },
  )
  return (topics.data?.items ?? []).map(({ id, name }) => ({ value: id, label: name }))
}

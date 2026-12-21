import { useSuspenseQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'

import { getSiteTagsListQueryOptions } from '../../generated/site-orval/site-tags/site-tags.ts'
import { tagSuggestionsParams } from '../../utils/listParams.ts'

// TagSuggestions hands the names of the Workspace's Tags to what it wraps: the Tags field suggests them.
export function TagSuggestions({
  workspaceId,
  children,
}: {
  workspaceId: string
  children: (names: string[]) => ReactNode
}) {
  const tags = useSuspenseQuery(
    getSiteTagsListQueryOptions(workspaceId, tagSuggestionsParams()),
  ).data
  return <>{children(tags.items.map((tag) => tag.name))}</>
}

import { useSuspenseQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'

import { tagSuggestionsQuery } from '../../utils/listQueries.ts'

// TagSuggestions hands the names of the Workspace's Tags to what it wraps: the Tags field suggests them.
export function TagSuggestions({
  workspaceId,
  children,
}: {
  workspaceId: string
  children: (names: string[]) => ReactNode
}) {
  const tags = useSuspenseQuery(tagSuggestionsQuery(workspaceId)).data
  return <>{children(tags.items.map((tag) => tag.name))}</>
}

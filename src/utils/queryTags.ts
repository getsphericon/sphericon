import type { QueryClient, QueryKey } from '@tanstack/react-query'

// tagsOf reads the operation tags a generated query or mutation key carries in its first element.
//
// invalidateOwn invalidates every query that carries one of the operation tags of `key`: the
// queries of its own resource (its list, its detail).
export async function invalidateOwn(queryClient: QueryClient, key: QueryKey | undefined) {
  const own = new Set(tagsOf(key))
  return queryClient.invalidateQueries({
    predicate: (query) => tagsOf(query.queryKey).some((tag) => own.has(tag)),
  })
}

function tagsOf(key: QueryKey | undefined): readonly string[] {
  const head: unknown = key?.[0]
  if (typeof head !== 'object' || head === null || !('tags' in head) || !Array.isArray(head.tags)) {
    return []
  }
  return head.tags.filter((tag): tag is string => typeof tag === 'string')
}

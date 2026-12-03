import { skipToken } from '@tanstack/react-query'
import type { QueryFunction, SkipToken } from '@tanstack/react-query'

// suspenseInfinite takes generated `…InfiniteOptions` for useSuspenseInfiniteQuery. The generated
// options type their function as possibly skipToken, which a suspense query refuses (a generated
// one is always a function; anything else throws).
export function suspenseInfinite<TQueryFnData, TKey extends readonly unknown[], TPageParam>({
  queryKey,
  queryFn,
}: {
  queryKey: TKey
  queryFn?: QueryFunction<TQueryFnData, TKey, TPageParam> | SkipToken
}) {
  if (queryFn === undefined || queryFn === skipToken) {
    throw new Error('A suspense query is read with a query function')
  }
  return { queryKey, queryFn }
}

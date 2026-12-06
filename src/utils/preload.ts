import { noop } from '@tanstack/react-query'
import type { QueryClient, QueryExecuteOptions, QueryKey } from '@tanstack/react-query'
import { notFound } from '@tanstack/react-router'

import { hasErrorStatus } from './apiErrors.ts'

// preload is a route loader's read of what its page shows, so a hovered link opens the page with
// its data. A record already cached (the hover loaded it) is used as it is, not fetched again on
// the click; a failure is left to the page, whose QueryBoundary shows it inline.
export async function preload<TQueryFnData, TError, TData, TQueryKey extends QueryKey>(
  queryClient: QueryClient,
  options: QueryExecuteOptions<TQueryFnData, TError, TData, TQueryFnData, TQueryKey>,
): Promise<void> {
  await queryClient.query({ ...options, staleTime: 'static' }).catch(noop)
}

// preloadFound is preload for a route whose record may not be at its address: one the server does
// not find (404) is the router's not-found page, as an address no route matches, where any other
// failure is left to the page. A route of one Channel's Broadcast reads it on that Channel, so a
// Broadcast of another is not found there (ADR 0210).
export async function preloadFound<TQueryFnData, TError, TData, TQueryKey extends QueryKey>(
  queryClient: QueryClient,
  options: QueryExecuteOptions<TQueryFnData, TError, TData, TQueryFnData, TQueryKey>,
): Promise<void> {
  try {
    await queryClient.query({ ...options, staleTime: 'static' })
  } catch (error) {
    if (hasErrorStatus(error, [404])) {
      throw notFound()
    }
  }
}

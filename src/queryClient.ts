import { MutationCache, QueryCache, QueryClient } from '@tanstack/react-query'
import type { DefaultOptions, Mutation } from '@tanstack/react-query'

import { siteWorkspacesListQueryKey } from './generated/site/@tanstack/react-query.gen.ts'
import { isSecondFactorRequiredError } from './utils/apiErrors.ts'

declare module '@tanstack/react-query' {
  interface Register {
    mutationMeta: {
      // false for a mutation that changes nothing stored (a dry run, a preview, an export) or ends
      // the session: it invalidates nothing, whether it succeeds or is refused.
      invalidates?: false
    }
  }
}

// How long a read is fresh: a guard, a loader and a remounted page reuse it meanwhile, and a write
// of this app invalidates it at once. A change made elsewhere shows once it is stale and read
// again, or when the window regains focus.
const STALE_TIME = 30_000

// invalidate reads every query again after a mutation, unless it changed nothing stored.
async function invalidate(mutation: Mutation<unknown, unknown>, client: QueryClient) {
  if (mutation.meta?.invalidates !== false) {
    await client.invalidateQueries()
  }
}

// createQueryClient builds the app's QueryClient. Every mutation, done or refused, invalidates every
// query: those on screen read again before the mutation's own onSuccess or onError runs
// (the cache's callback is awaited first, so a navigation from there finds the changed data, and the
// next attempt after a refusal is made on what is stored), the others are read afresh when next used.
// No write lists what it changed. The cache's onSettled would not do: it runs after the mutation's
// own onSuccess. A static query (a one-shot token's answer) is never refetched by it.
//
// A 403 second_factor_required on any query or mutation means the Workspace's Two-factor
// requirement withholds it from the User now (ADR 0020): the Workspace list is read again, and the
// server's `secondFactorWithheld` in it puts the enrollment screen in place of the page.
export function createQueryClient(defaultOptions: DefaultOptions = {}) {
  const queryClient: QueryClient = new QueryClient({
    defaultOptions: {
      ...defaultOptions,
      queries: { staleTime: STALE_TIME, ...defaultOptions.queries },
    },
    queryCache: new QueryCache({ onError: (error) => onRefusal(error) }),
    mutationCache: new MutationCache({
      // The callbacks' fourth and fifth arguments: the mutation and its context.
      onError: async (error, ...[, , mutation, { client }]) => {
        onRefusal(error)
        await invalidate(mutation, client)
      },
      onSuccess: async (...[, , , mutation, { client }]) => invalidate(mutation, client),
    }),
  })
  function onRefusal(error: Error) {
    if (isSecondFactorRequiredError(error)) {
      void queryClient.invalidateQueries({ queryKey: siteWorkspacesListQueryKey() })
    }
  }
  return queryClient
}

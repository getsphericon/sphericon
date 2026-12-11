import { MutationCache, QueryCache, QueryClient } from '@tanstack/react-query'
import type { DefaultOptions } from '@tanstack/react-query'

import { siteWorkspacesListQueryKey } from './generated/site/@tanstack/react-query.gen.ts'
import { isSecondFactorRequiredError } from './utils/apiErrors.ts'

declare module '@tanstack/react-query' {
  interface Register {
    mutationMeta: {
      // false for a mutation that changes nothing stored (a dry run, a preview, an export) or ends
      // the session: it invalidates nothing, whether it succeeds or is refused.
      invalidates?: false
      // true for the upload of a picture put into a message being written: while one runs, the
      // message holds no address for it, and that message's own Save and Send wait for it
      // (useUploadRunning).
      messagePicture?: true
    }
  }
}

// How long a read is fresh: a guard, a loader and a remounted page reuse it meanwhile, and a write
// of this app invalidates it at once. A change made elsewhere shows once it is stale and read
// again, or when the window regains focus.
const STALE_TIME = 30_000

// rereadShown reads again, after a refused write, every query that holds data, so the next attempt
// is made on what is stored. A query that holds none (a refused probe, such as the session of a
// signed-out visitor) is left alone: read again, it goes back to pending, and the loading state it
// drives would unmount the form whose refusal is about to show.
async function rereadShown(client: QueryClient) {
  await client.invalidateQueries({ predicate: (query) => query.state.data !== undefined })
}

// createQueryClient builds the app's QueryClient. Every mutation invalidates every query, and a
// refused one every query that holds data (rereadShown): those on screen read again before the
// mutation's own onSuccess or onError runs (the cache's callback is awaited first, so a navigation
// from there finds the changed data, and the next attempt after a refusal is made on what is
// stored), the others are read afresh when next used. No write lists what it changed, and one that
// changes nothing stored (`meta.invalidates: false`) reads nothing again. The cache's onSettled would
// not do: it runs after the mutation's own onSuccess. A static query (a one-shot token's answer) is
// never refetched by it.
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
        if (mutation.meta?.invalidates !== false) {
          await rereadShown(client)
        }
      },
      onSuccess: async (...[, , , mutation, { client }]) => {
        if (mutation.meta?.invalidates !== false) {
          await client.invalidateQueries()
        }
      },
    }),
  })
  function onRefusal(error: Error) {
    if (isSecondFactorRequiredError(error)) {
      void queryClient.invalidateQueries({ queryKey: siteWorkspacesListQueryKey() })
    }
  }
  return queryClient
}

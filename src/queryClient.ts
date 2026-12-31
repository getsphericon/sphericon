import { MutationCache, QueryCache, QueryClient } from '@tanstack/react-query'
import type { DefaultOptions } from '@tanstack/react-query'

import { getSiteWorkspacesListQueryKey } from './generated/site-orval/site-workspaces/site-workspaces.ts'
import { hasErrorStatus, isSecondFactorRequiredError } from './utils/apiErrors.ts'

declare module '@tanstack/react-query' {
  interface Register {
    mutationMeta: {
      // false for a mutation that changes nothing stored (a dry run, a preview, an export) or ends
      // the session: it invalidates nothing, whether it succeeds or is refused.
      invalidates?: false
      // The editor (its page's path) of the upload of a picture put into a message being written:
      // while one runs, the message holds no address for it, and that editor's own Save and Send
      // wait for it (useUploadRunning).
      messagePicture?: string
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

// Orval uses the URL for reads and the operation ID for writes.
function isStaffKey(key: readonly unknown[] | undefined) {
  // Orval prefixes infinite reads with 'infinite' and POST reads with their verb.
  const start = key?.[0] === 'infinite' ? 1 : 0
  const operation = key?.[start] === 'POST' ? key[start + 1] : key?.[start]
  return (
    typeof operation === 'string' &&
    (operation.startsWith('/ui-staff/') || /^staff[A-Z]/.test(operation))
  )
}

// The Staff guard discards its session data without affecting a signed-in Site user.
export function clearStaffQueries(client: QueryClient) {
  client.removeQueries({ predicate: (query) => isStaffKey(query.queryKey) })
}

// The router is made over this client (its context) and the client's cache callbacks need the
// router: the cycle is broken by late binding, once, here. A handler passed to createQueryClient
// would have to name the router before it exists, which `no-use-before-define` refuses.
const staffSessionHandlers = new WeakMap<QueryClient, () => Promise<unknown>>()

// onStaffSessionEnded sets what the client does when a Staff session ends: the router's
// invalidation, which re-runs its guard.
export function onStaffSessionEnded(client: QueryClient, handler: () => Promise<unknown>) {
  staffSessionHandlers.set(client, handler)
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
//
// A 401 on any Staff query or mutation means the Staff session ended: the Staff queries are marked
// stale, so the guard reads the session again, and the handler set by `onStaffSessionEnded` (the
// router's invalidation) re-runs the guard, which clears the cache and goes to the login. One run
// at a time: the guard's own refused read is not a second one.
export function createQueryClient(defaultOptions: DefaultOptions = {}) {
  const queryClient: QueryClient = new QueryClient({
    defaultOptions: {
      ...defaultOptions,
      queries: { staleTime: STALE_TIME, ...defaultOptions.queries },
    },
    queryCache: new QueryCache({
      onError: (error, query) => onRefusal(error, isStaffKey(query.queryKey)),
    }),
    mutationCache: new MutationCache({
      // The callbacks' fourth and fifth arguments: the mutation and its context.
      onError: async (error, ...[, , mutation, { client }]) => {
        onRefusal(error, isStaffKey(mutation.options.mutationKey))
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
  let ending = false
  async function endStaffSession() {
    const handler = staffSessionHandlers.get(queryClient)
    if (ending || !handler) {
      return
    }
    ending = true
    try {
      await queryClient.invalidateQueries({
        predicate: (query) => isStaffKey(query.queryKey),
        refetchType: 'none',
      })
      await handler()
    } finally {
      ending = false
    }
  }
  function onRefusal(error: Error, staff: boolean) {
    if (!staff && isSecondFactorRequiredError(error)) {
      void queryClient.invalidateQueries({ queryKey: getSiteWorkspacesListQueryKey() })
    }
    if (staff && hasErrorStatus(error, [401])) {
      void endStaffSession()
    }
  }
  return queryClient
}

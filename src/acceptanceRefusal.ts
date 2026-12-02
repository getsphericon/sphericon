import type {
  MutationCacheNotifyEvent,
  QueryCacheNotifyEvent,
  QueryClient,
} from '@tanstack/react-query'
import type { AnyRouter } from '@tanstack/react-router'

import { siteUserGetMeQueryKey } from './generated/site/@tanstack/react-query.gen.ts'
import { Route as acceptanceRoute } from './routes/acceptance.tsx'
import { isAcceptancePendingError } from './utils/apiErrors.ts'

// sendAcceptanceRefusals sends a User already in the app to the accept-or-sign-out screen once the
// server refuses one of their requests with 403 acceptance_pending (ADR 0062): a new version of a
// required item was published after the app loaded the User. The cached User is dropped, so the
// screen's guard reads the pending acceptances afresh, and the page they were on is resumed once
// they accept. The app wires it once, over its client and the router built from it.
export function sendAcceptanceRefusals(queryClient: QueryClient, router: AnyRouter) {
  // Only a refusal as it arrives counts: a query keeps its last error while it fetches again, and
  // that stale refusal must not send back a User who has accepted since. A query and a mutation
  // are refused alike.
  const onRefusal = (event: QueryCacheNotifyEvent | MutationCacheNotifyEvent) => {
    const { location } = router.state
    if (
      event.type !== 'updated' ||
      event.action.type !== 'error' ||
      !isAcceptancePendingError(event.action.error) ||
      location.pathname === acceptanceRoute.to
    ) {
      return
    }
    queryClient.removeQueries({ queryKey: siteUserGetMeQueryKey() })
    void router.navigate({ to: acceptanceRoute.to, search: { redirect: location.href } })
  }
  queryClient.getQueryCache().subscribe(onRefusal)
  queryClient.getMutationCache().subscribe(onRefusal)
}

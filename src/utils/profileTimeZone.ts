import type { QueryClient } from '@tanstack/react-query'

import { getSiteUserGetMeQueryKey } from '../generated/site-orval/site-user/site-user.ts'

// profileTimeZone is the User time zone (ADR 0068) a route's loader reads from the profile in the
// cache, the one the signed-in guard has loaded: undefined for the browser's. It is what the
// loader's query shares its key with the page's (useTimeZone).
export function profileTimeZone(queryClient: QueryClient): string | undefined {
  return queryClient.getQueryData(getSiteUserGetMeQueryKey())?.timezone ?? undefined
}

import type { QueryClient } from '@tanstack/react-query'
import { redirect } from '@tanstack/react-router'

import { getSiteUserGetMeQueryOptions } from './generated/site-orval/site-user/site-user.ts'
import { Route as loginRoute } from './routes/sign-in.tsx'
import { hasErrorStatus } from './utils/apiErrors.ts'

// The signed-in user, read through the query cache (fresh for the QueryClient's staleTime; any
// write, the survey's answer included, invalidates it). A 401 sends the visitor to the login,
// remembering `returnTo` when the guard guards a page worth coming back to. This module imports
// no route that has a guard, so the survey's own route can use it without a cycle.
export async function requireUser(queryClient: QueryClient, returnTo?: string) {
  try {
    return await queryClient.query(getSiteUserGetMeQueryOptions())
  } catch (error) {
    if (!hasErrorStatus(error, [401])) {
      throw error
    }
    throw redirect(
      returnTo ? { to: loginRoute.to, search: { redirect: returnTo } } : { to: loginRoute.to },
    )
  }
}

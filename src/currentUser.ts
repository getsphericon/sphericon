import type { QueryClient } from '@tanstack/react-query'
import { redirect } from '@tanstack/react-router'

import { getSiteUserGetMeQueryOptions } from './generated/site-orval/site-user/site-user.ts'
import { Route as loginRoute } from './routes/sign-in.tsx'
import { hasErrorStatus } from './utils/apiErrors.ts'

// What a guard reads of the visitor. A 401 sends them to the login, remembering `returnTo` when the
// guard guards a page worth coming back to.
export async function orSignIn<Data>(read: Promise<Data>, returnTo?: string) {
  try {
    return await read
  } catch (error) {
    if (!hasErrorStatus(error, [401])) {
      throw error
    }
    throw redirect(
      returnTo ? { to: loginRoute.to, search: { redirect: returnTo } } : { to: loginRoute.to },
    )
  }
}

// The signed-in user, read through the query cache (fresh for the QueryClient's staleTime; any
// write, the survey's answer included, invalidates it). This module imports no route that has a
// guard, so the survey's own route can use it without a cycle.
export async function requireUser(queryClient: QueryClient, returnTo?: string) {
  return await orSignIn(queryClient.query(getSiteUserGetMeQueryOptions()), returnTo)
}

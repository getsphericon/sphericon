import type { QueryClient } from '@tanstack/react-query'
import { redirect } from '@tanstack/react-router'

import { requireUser } from './currentUser.ts'
import { getSiteWorkspacesListQueryOptions } from './generated/site-orval/site-workspaces/site-workspaces.ts'
import { Route as loginRoute } from './routes/sign-in.tsx'
import { Route as signupSurveyRoute } from './routes/sign-up_/survey.tsx'
import { hasErrorStatus } from './utils/apiErrors.ts'

// Their workspaces, read through the cache the layouts share.
async function workspacesFor(queryClient: QueryClient, returnTo?: string) {
  try {
    return await queryClient.query(getSiteWorkspacesListQueryOptions())
  } catch (error) {
    if (!hasErrorStatus(error, [401])) {
      throw error
    }
    throw redirect(
      returnTo ? { to: loginRoute.to, search: { redirect: returnTo } } : { to: loginRoute.to },
    )
  }
}

// The signed-in user's workspaces for a guarded page. A 401 sends the visitor to the login,
// remembering `returnTo` when the guard guards a page worth coming back to. A User who owes the
// Sign-up survey is sent to it before any page of the app, whatever page was asked for.
export async function requireWorkspaces(queryClient: QueryClient, returnTo?: string) {
  const me = await requireUser(queryClient, returnTo)
  if (me.signupSurveyDue) {
    throw redirect({ to: signupSurveyRoute.to })
  }
  return await workspacesFor(queryClient, returnTo)
}

import type { QueryClient } from '@tanstack/react-query'
import { redirect } from '@tanstack/react-router'

import { orSignIn, requireUser } from './currentUser.ts'
import { getSiteFirstOrganizationGetQueryOptions } from './generated/site-orval/site-user/site-user.ts'
import { getSiteWorkspacesListQueryOptions } from './generated/site-orval/site-workspaces/site-workspaces.ts'
import { Route as nameOrganizationRoute } from './routes/sign-up_/organization.tsx'
import { Route as signupSurveyRoute } from './routes/sign-up_/survey.tsx'

// The signed-in user's workspaces for a guarded page. A 401 sends the visitor to the login,
// remembering `returnTo` when the guard guards a page worth coming back to. A User with no
// Workspace who is to name an Organization (ADR 0411, the server's rule) meets that screen instead
// of any page that leads to a Workspace; a page that is the User's own (`unnamed: 'stay'`) lets
// them be. After it, a User who owes the Sign-up survey is sent to the survey before any page of
// the app, whatever page was asked for.
export async function requireWorkspaces(
  queryClient: QueryClient,
  returnTo?: string,
  { unnamed = 'name' }: { unnamed?: 'name' | 'stay' } = {},
) {
  const me = await requireUser(queryClient, returnTo)
  // Read through the cache the layouts share.
  const workspaces = await orSignIn(
    queryClient.query(getSiteWorkspacesListQueryOptions()),
    returnTo,
  )
  if (workspaces.length === 0) {
    const first = await orSignIn(
      queryClient.query(getSiteFirstOrganizationGetQueryOptions()),
      returnTo,
    )
    if (first.due) {
      if (unnamed === 'stay') {
        return workspaces
      }
      throw redirect({ to: nameOrganizationRoute.to })
    }
  }
  if (me.signupSurveyDue) {
    throw redirect({ to: signupSurveyRoute.to })
  }
  return workspaces
}

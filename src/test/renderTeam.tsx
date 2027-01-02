import { NewInvitationModal } from '../pages/workspace/InvitationsSection.tsx'
import { NewJoinDomainModal } from '../pages/workspace/JoinDomainsSection.tsx'
import {
  TeamAccess,
  TeamInvitations,
  TeamMembers,
  TeamPage,
} from '../pages/workspace/settings/team.tsx'
import { Route as teamRoute } from '../routes/workspaces/$workspaceId/settings/team.tsx'
import { Route as accessRoute } from '../routes/workspaces/$workspaceId/settings/team/access.tsx'
import { Route as newJoinDomainRoute } from '../routes/workspaces/$workspaceId/settings/team/access/join-domains/new.tsx'
import { Route as membersRoute } from '../routes/workspaces/$workspaceId/settings/team/index.tsx'
import { Route as invitationsRoute } from '../routes/workspaces/$workspaceId/settings/team/invitations.tsx'
import { Route as newInvitationRoute } from '../routes/workspaces/$workspaceId/settings/team/invitations/new.tsx'
import { renderWithRouter } from './renderWithRouter.tsx'
import { routeMount, routePath } from './routeMount.ts'

// The addresses of the Team page, its tabs and their dialogs.
const WORKSPACE = { workspaceId: '101' }
const TEAM = routePath(teamRoute, WORKSPACE)
export const TEAM_INVITATIONS = routePath(invitationsRoute, WORKSPACE)
export const NEW_INVITATION = routePath(newInvitationRoute, WORKSPACE)
export const TEAM_ACCESS = routePath(accessRoute, WORKSPACE)
export const NEW_JOIN_DOMAIN = routePath(newJoinDomainRoute, WORKSPACE)

// The Team page as its routes draw it, for tests: each tab under the page, and each tab's dialog
// over it.
export async function renderTeam(initialPath = TEAM) {
  return renderWithRouter(<TeamPage />, {
    ...routeMount(teamRoute, WORKSPACE),
    initialPath,
    destinations: [
      { route: membersRoute, ui: <TeamMembers /> },
      { route: invitationsRoute, ui: <TeamInvitations /> },
      { route: newInvitationRoute, ui: <NewInvitationModal /> },
      { route: accessRoute, ui: <TeamAccess /> },
      { route: newJoinDomainRoute, ui: <NewJoinDomainModal /> },
    ],
  })
}

import { Stack, Tabs } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { Link, Outlet, useMatch } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { MissingPermission } from '../../../components/MissingPermission.tsx'
import { AddButtonLink } from '../../../components/PageHeader.tsx'
import type { SiteWorkspaceResource } from '../../../generated/site-orval/models.ts'
import { Route as teamRoute } from '../../../routes/workspaces/$workspaceId/settings/team.tsx'
import { Route as accessRoute } from '../../../routes/workspaces/$workspaceId/settings/team/access.tsx'
import { Route as membersRoute } from '../../../routes/workspaces/$workspaceId/settings/team/index.tsx'
import { Route as invitationsRoute } from '../../../routes/workspaces/$workspaceId/settings/team/invitations.tsx'
import { Route as newInvitationRoute } from '../../../routes/workspaces/$workspaceId/settings/team/invitations/new.tsx'
import { can } from '../../../utils/permissions.ts'
import { workspaceOptions } from '../../../utils/workspace.ts'
import { InvitationsSection } from '../InvitationsSection.tsx'
import { JoinDomainsSection } from '../JoinDomainsSection.tsx'
import { JoinLinkSection } from '../JoinLinkSection.tsx'
import { MembersSection } from '../MembersSection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

// Access holds the ways in that need no personal invitation: who manages none sees no tab.
const managesWaysIn = (workspace: SiteWorkspaceResource) =>
  can(workspace, 'members:manage') || can(workspace, 'join_domains:manage')

// TeamPage is the frame of the Team page's tabs, each a path of its own (ADR 0348).
export function TeamPage() {
  const { t } = useTranslation()
  const { workspaceId } = teamRoute.useParams()
  const onInvitations = useMatch({ from: invitationsRoute.id, shouldThrow: false }) !== undefined
  const onAccess = useMatch({ from: accessRoute.id, shouldThrow: false }) !== undefined
  let openTab: typeof teamRoute.to | typeof invitationsRoute.to | typeof accessRoute.to =
    teamRoute.to
  if (onInvitations) {
    openTab = invitationsRoute.to
  }
  if (onAccess) {
    openTab = accessRoute.to
  }

  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={t(($) => $.settings.nav.team)}
      renderAdd={(workspace) =>
        can(workspace, 'members:manage') ? (
          <AddButtonLink
            label={t(($) => $.settings.members.add)}
            to={newInvitationRoute.to}
            params={{ workspaceId }}
            search
          />
        ) : null
      }
    >
      {(workspace) => (
        <Tabs value={openTab}>
          <Tabs.List aria-label={t(($) => $.settings.nav.team)}>
            {[
              { to: teamRoute.to, label: t(($) => $.settings.members.title), shown: true },
              {
                to: invitationsRoute.to,
                label: t(($) => $.settings.members.invitationsTitle),
                shown: true,
              },
              {
                to: accessRoute.to,
                label: t(($) => $.settings.members.accessTitle),
                shown: managesWaysIn(workspace),
              },
            ]
              .filter(({ shown }) => shown)
              .map(({ to, label }) => (
                <Tabs.Tab
                  key={to}
                  value={to}
                  renderRoot={(props) => (
                    <Link
                      {...props}
                      to={to}
                      params={{ workspaceId }}
                      preload="intent"
                      activeOptions={{ exact: true }}
                    />
                  )}
                >
                  {label}
                </Tabs.Tab>
              ))}
          </Tabs.List>
          {/* An Access address without its tab has no panel either: nothing would label it. */}
          {onAccess && !managesWaysIn(workspace) ? (
            <Outlet />
          ) : (
            <Tabs.Panel value={openTab} pt="md">
              <Outlet />
            </Tabs.Panel>
          )}
        </Tabs>
      )}
    </SettingsFrame>
  )
}

export function TeamMembers() {
  const { workspaceId } = membersRoute.useParams()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  // The page draws its tabs once the Workspace is loaded.
  return workspace ? <MembersSection workspace={workspace} /> : null
}

// The tab's dialog of a new Invitation is its child route.
export function TeamInvitations() {
  const { workspaceId } = invitationsRoute.useParams()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  return (
    <>
      {workspace ? <InvitationsSection workspace={workspace} /> : null}
      <Outlet />
    </>
  )
}

// The tab's dialog of a new Join domain is its child route: the domains' section mounts it, and the
// tab does for who sees no such section, whom the dialog tells why.
export function TeamAccess() {
  const { t } = useTranslation()
  const { workspaceId } = accessRoute.useParams()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  if (!workspace) {
    return null
  }
  return (
    <>
      {managesWaysIn(workspace) ? (
        <Stack gap="xl">
          {can(workspace, 'members:manage') ? <JoinLinkSection workspaceId={workspaceId} /> : null}
          {can(workspace, 'join_domains:manage') ? (
            <JoinDomainsSection workspaceId={workspaceId} />
          ) : null}
        </Stack>
      ) : (
        <MissingPermission message={t(($) => $.settings.members.accessMissing)} />
      )}
      {can(workspace, 'join_domains:manage') ? null : <Outlet />}
    </>
  )
}

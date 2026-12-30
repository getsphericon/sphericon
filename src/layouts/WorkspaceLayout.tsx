import { Alert, Stack, Text } from '@mantine/core'
import { IconPlayerPause } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useMatch, useMatches } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { RunningVersion } from '../components/HelpMenu.tsx'
import { HoldActionLink } from '../components/HoldActionLink.tsx'
import { Icon } from '../components/Icon.tsx'
import { AnchorLink } from '../components/RouterLink.tsx'
import { UpdateBanner } from '../components/UpdateBanner.tsx'
import { UserMenu } from '../components/UserMenu.tsx'
import type { SiteWorkspaceResource } from '../generated/site-orval/models.ts'
import { getSiteWorkspacesListQueryOptions } from '../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useAttentionCount } from '../hooks/useAttentionRows.ts'
import { Route as overviewRoute } from '../routes/workspaces/$workspaceId/index.tsx'
import { Route as workspaceRoute } from '../routes/workspaces/$workspaceId/route.tsx'
import { can } from '../utils/permissions.ts'
import { secondFactorStanding } from '../utils/secondFactorStanding.ts'
import { AppNavbar } from './AppNavbar.tsx'
import { DashboardShell } from './DashboardShell.tsx'
import { SecondFactorBlocked, SecondFactorGraceBanner } from './SecondFactorNotice.tsx'
import { SettingsNavbar } from './SettingsNavbar.tsx'
import { WorkspaceMenu } from './WorkspaceMenu.tsx'

// SuspensionBanner tells the owner that outbound sending is frozen and why (ADR 0007).
// Login, reads and tracking keep working, so it is a notice, not a lockout.
function SuspensionBanner({
  reason,
  supportEmail,
}: {
  reason: string | null | undefined
  supportEmail: string | null | undefined
}) {
  const { t } = useTranslation()
  return (
    <Alert color="red" title={t(($) => $.workspaceSuspension.title)} mb="md">
      {t(($) => $.workspaceSuspension.description)}
      {reason ? ` ${t(($) => $.workspaceSuspension.reason, { reason })}` : ''}{' '}
      {supportEmail
        ? t(($) => $.workspaceSuspension.appealSupport, { email: supportEmail })
        : t(($) => $.workspaceSuspension.appealAdmin)}
    </Alert>
  )
}

// HoldAction points a member who holds holds:resolve to where the setter of a hold says it can
// be resolved, and tells anyone else to ask an Owner or Admin; a hold with no action URL renders
// nothing.
function HoldAction({
  canResolve,
  actionUrl,
}: {
  canResolve: boolean
  actionUrl: string | null | undefined
}) {
  const { t } = useTranslation()
  if (!actionUrl) {
    return null
  }
  return canResolve ? (
    <HoldActionLink actionUrl={actionUrl} />
  ) : (
    <Text size="sm">{t(($) => $.workspaceHold.actionContact)}</Text>
  )
}

// HoldBanner tells every member that outbound sending is held (ADR 0009): each setter's message as
// given, which says why and what happens next (ADR 0209), with the button to resolve it when the
// setter gave an address. A hold of the Organization (ADR 0411) stands beside the Workspace's own:
// its address comes only to a person with a role in the Organization, and Owners and Admins are
// told which Organization Owners to turn to. The banner is deliberately not the suspension one:
// another color and icon, another title.
function HoldBanner({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t, i18n } = useTranslation()
  const canResolve = can(workspace, 'holds:resolve')
  const contacts = workspace.organizationHoldContacts
  return (
    <Alert
      color="yellow"
      icon={<Icon icon={IconPlayerPause} />}
      title={t(($) => $.workspaceHold.title)}
      mb="md"
    >
      <Stack>
        {workspace.holds.map((hold) => (
          <Stack key={hold.id} gap="xs" align="flex-start">
            <Text size="sm">{hold.message}</Text>
            <HoldAction canResolve={canResolve} actionUrl={hold.actionUrl} />
          </Stack>
        ))}
        {workspace.organizationHolds.map((hold) => (
          <Stack key={`organization-${hold.id}`} gap="xs" align="flex-start">
            <Text size="sm">{hold.message}</Text>
            {hold.actionUrl ? <HoldActionLink actionUrl={hold.actionUrl} /> : null}
          </Stack>
        ))}
        {contacts.length > 0 ? (
          <Text size="sm">
            {t(($) => $.workspaceHold.organizationContacts, {
              names: new Intl.ListFormat(i18n.language).format(contacts),
            })}
          </Text>
        ) : null}
        {workspace.organizationHolds.length > 0 && !canResolve ? (
          <Text size="sm">{t(($) => $.workspaceHold.actionContact)}</Text>
        ) : null}
      </Stack>
    </Alert>
  )
}

// WorkspaceLayout is the shell for workspace-scoped pages (overview, contacts, activity; workspace
// settings under its own sidebar): the Workspace's menu over its navigation, the person's at the foot.
// Under a Two-factor requirement it shows the grace banner, and once the grace is over it replaces
// the page with the screen that leads to enrollment.
export function WorkspaceLayout() {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  // An area that declares its own sidebar (the settings) swaps the workspace one for it. The boolean
  // is selected, so a search param or a page change inside an area does not re-render the shell.
  const inSettings = useMatches({
    select: (matches) => matches.some(({ staticData }) => staticData.settingsSidebar),
  })
  // The overview is the page itself there, not a link over it.
  const onOverview = useMatch({
    from: overviewRoute.id,
    shouldThrow: false,
    select: () => true,
  })
  const { data: workspaces = [] } = useQuery(getSiteWorkspacesListQueryOptions())
  const current = workspaces.find((w) => w.id === workspaceId)
  const standing = secondFactorStanding(current)
  const attentionCount = useAttentionCount(workspaceId)

  return (
    <DashboardShell
      // The settings' own sidebar has no entry of Needs attention to lead to.
      attentionCount={inSettings ? 0 : attentionCount}
      context={<WorkspaceMenu workspaceId={workspaceId} workspaces={workspaces} />}
      home={
        onOverview ? undefined : (
          <AnchorLink to={overviewRoute.to} params={{ workspaceId }}>
            {t(($) => $.nav.overview)}
          </AnchorLink>
        )
      }
      sidebar={
        inSettings ? (
          <SettingsNavbar workspaceId={workspaceId} />
        ) : (
          <AppNavbar workspaceId={workspaceId} />
        )
      }
      banner={
        <>
          <UpdateBanner />
          {current?.suspendedAt ? (
            <SuspensionBanner
              reason={current.suspensionReason}
              supportEmail={current.supportEmail}
            />
          ) : null}
          {current && (current.holds.length > 0 || current.organizationHolds.length > 0) ? (
            <HoldBanner workspace={current} />
          ) : null}
          {standing.kind === 'grace' ? <SecondFactorGraceBanner endsAt={standing.endsAt} /> : null}
        </>
      }
      content={
        standing.kind === 'blocked' ? <SecondFactorBlocked workspace={current} /> : undefined
      }
      person={<UserMenu />}
      version={<RunningVersion />}
    />
  )
}

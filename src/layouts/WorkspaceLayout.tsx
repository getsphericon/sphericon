import { Alert, Button, Group, Select, Stack, Text } from '@mantine/core'
import { IconPlayerPause, IconPlus, IconSettings } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useMatches, useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { Icon } from '../components/Icon.tsx'
import { UpdateBanner } from '../components/UpdateBanner.tsx'
import { UserMenu } from '../components/UserMenu.tsx'
import type { SiteWorkspaceResource } from '../generated/site-orval/models.ts'
import { getSiteWorkspacesListQueryOptions } from '../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useAttentionCount } from '../hooks/useAttentionRows.ts'
import { Route as overviewRoute } from '../routes/workspaces/$workspaceId/index.tsx'
import { Route as workspaceRoute } from '../routes/workspaces/$workspaceId/route.tsx'
import { Route as settingsRoute } from '../routes/workspaces/$workspaceId/settings/index.tsx'
import { Route as newWorkspaceRoute } from '../routes/workspaces/new.tsx'
import { can } from '../utils/permissions.ts'
import { secondFactorStanding } from '../utils/secondFactorStanding.ts'
import { AppNavbar } from './AppNavbar.tsx'
import { AttentionNavLink } from './AttentionNavLink.tsx'
import { DashboardShell } from './DashboardShell.tsx'
import { SecondFactorBlocked, SecondFactorGraceBanner } from './SecondFactorNotice.tsx'
import { SettingsNavbar } from './SettingsNavbar.tsx'
import { WorkspaceNavLink } from './WorkspaceNavLink.tsx'

// The last option of the switcher is not a Workspace: choosing it opens the create screen.
const CREATE_OPTION = '+new'

// WorkspaceSwitcher changes the active workspace by navigating to its
// /w/{workspaceId} route. Each option shows the Workspace's id under its name, labeled as one,
// to tell same-named ones apart and to match the id in the URL; the last option creates a
// Workspace.
function WorkspaceSwitcher({
  workspaceId,
  workspaces,
}: {
  workspaceId: string
  workspaces: SiteWorkspaceResource[]
}) {
  const navigate = useNavigate()
  const { t } = useTranslation()
  const createLabel = t(($) => $.createWorkspace.switcherLabel)
  const data = [
    ...workspaces.map((w) => ({ value: w.id, label: w.name })),
    { value: CREATE_OPTION, label: createLabel },
  ]

  return (
    <Select
      data={data}
      value={workspaceId}
      aria-label={t(($) => $.accessibility.workspace)}
      allowDeselect={false}
      renderOption={({ option }) =>
        option.value === CREATE_OPTION ? (
          <Group gap="xs" wrap="nowrap">
            <Icon icon={IconPlus} />
            <Text size="sm">{option.label}</Text>
          </Group>
        ) : (
          <div>
            <Text size="sm">{option.label}</Text>
            <Text size="xs" c="dimmed">
              {t(($) => $.workspaceSwitcher.id, { id: option.value })}
            </Text>
          </div>
        )
      }
      onChange={(value) => {
        if (value === CREATE_OPTION) {
          void navigate({ to: newWorkspaceRoute.to })
        } else if (value && value !== workspaceId) {
          void navigate({ to: overviewRoute.to, params: { workspaceId: value } })
        }
      }}
    />
  )
}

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
    <Button component="a" href={actionUrl} variant="default">
      {t(($) => $.workspaceHold.actionLink)}
    </Button>
  ) : (
    <Text size="sm">{t(($) => $.workspaceHold.actionContact)}</Text>
  )
}

// HoldBanner tells every member that outbound sending is held (ADR 0009): each setter's message as
// given, which says why and what happens next (ADR 0275), with the button to resolve it when the
// setter gave an address. It is deliberately not the suspension banner: another color and icon,
// another title.
function HoldBanner({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const canResolve = can(workspace, 'holds:resolve')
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
      </Stack>
    </Alert>
  )
}

// WorkspaceLayout is the shell for workspace-scoped pages (overview, contacts, activity; workspace
// settings under its own sidebar): the workspace sidebar, the search in the middle of the header
// (outside the settings, whose sidebar is their own way around), and the switcher at its right.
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
  const { data: workspaces = [] } = useQuery(getSiteWorkspacesListQueryOptions())
  const current = workspaces.find((w) => w.id === workspaceId)
  const standing = secondFactorStanding(current)
  const attentionCount = useAttentionCount(workspaceId)

  return (
    <DashboardShell
      // The settings' own sidebar has no entry of Needs attention to lead to.
      attentionCount={inSettings ? 0 : attentionCount}
      context={<WorkspaceSwitcher workspaceId={workspaceId} workspaces={workspaces} />}
      // Needs attention and the settings stand apart from the workspace's sections, at the bottom;
      // inside the settings their own sidebar leads back.
      sidebarBottom={
        inSettings ? null : (
          <>
            <AttentionNavLink workspaceId={workspaceId} />
            <WorkspaceNavLink
              workspaceId={workspaceId}
              page={{
                route: settingsRoute,
                label: t(($) => $.nav.settings),
                icon: <Icon icon={IconSettings} />,
              }}
            />
          </>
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
          {current && current.holds.length > 0 ? <HoldBanner workspace={current} /> : null}
          {standing.kind === 'grace' ? <SecondFactorGraceBanner endsAt={standing.endsAt} /> : null}
        </>
      }
      content={
        standing.kind === 'blocked' ? <SecondFactorBlocked workspace={current} /> : undefined
      }
      headerRight={<UserMenu workspaceId={workspaceId} />}
    />
  )
}

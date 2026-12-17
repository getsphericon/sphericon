import { NavLink, Stack } from '@mantine/core'
import {
  IconArrowLeft,
  IconCode,
  IconFingerprint,
  IconHistory,
  IconKey,
  IconLock,
  IconMessages,
  IconPlugConnected,
  IconRadar,
  IconRobot,
  IconSettings,
  IconShieldLock,
  IconUsers,
  IconWorldWww,
} from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useMatches } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { zIntegrationChannel } from '../generated/site/zod.gen.ts'
import { Route as overviewRoute } from '../routes/workspaces/$workspaceId/index.tsx'
import { Route as aiAgentsRoute } from '../routes/workspaces/$workspaceId/settings/ai-agents.tsx'
import { Route as apiKeysRoute } from '../routes/workspaces/$workspaceId/settings/api-keys.tsx'
import { Route as auditLogRoute } from '../routes/workspaces/$workspaceId/settings/audit-log.tsx'
import { Route as connectionsRoute } from '../routes/workspaces/$workspaceId/settings/connections.tsx'
import { Route as domainsRoute } from '../routes/workspaces/$workspaceId/settings/domains.tsx'
import { Route as generalRoute } from '../routes/workspaces/$workspaceId/settings/index.tsx'
import { Route as credentialsRoute } from '../routes/workspaces/$workspaceId/settings/integrations/$integrationId/credentials.tsx'
import { Route as privacyRoute } from '../routes/workspaces/$workspaceId/settings/privacy.tsx'
import { Route as securityRoute } from '../routes/workspaces/$workspaceId/settings/security.tsx'
import { Route as teamRoute } from '../routes/workspaces/$workspaceId/settings/team.tsx'
import { Route as trackingIdentityRoute } from '../routes/workspaces/$workspaceId/settings/tracking/identity.tsx'
import { Route as trackingRoute } from '../routes/workspaces/$workspaceId/settings/tracking/index.tsx'
import { Route as trackingSourcesRoute } from '../routes/workspaces/$workspaceId/settings/tracking/sources.tsx'
import { Route as webhooksRoute } from '../routes/workspaces/$workspaceId/settings/webhooks.tsx'
import { channelIcons } from '../utils/channelIcons.ts'
import { channelRoutes } from '../utils/channelRoutes.ts'
import { can } from '../utils/permissions.ts'
import { resourceIcons } from '../utils/resourceIcons.ts'
import { workspaceOptions } from '../utils/workspace.ts'
import { WorkspaceNavLink } from './WorkspaceNavLink.tsx'
import type { WorkspaceNavPage } from './WorkspaceNavLink.tsx'

export function SettingsNavbar({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const { data: workspace } = useQuery(workspaceOptions(workspaceId))

  const currentPage = useMatches({ select: (matches) => matches.at(-1)?.routeId })
  const viewingChannel =
    currentPage === credentialsRoute.id ||
    zIntegrationChannel.options.some((channel) => channelRoutes[channel] === currentPage)

  const pages: WorkspaceNavPage[] = [
    {
      route: overviewRoute,
      label: t(($) => $.settings.backToWorkspace),
      icon: <IconArrowLeft size={18} />,
      exact: true,
    },
    {
      route: generalRoute,
      label: t(($) => $.settings.nav.general),
      icon: <IconSettings size={18} />,
      exact: true,
    },
    { route: teamRoute, label: t(($) => $.settings.nav.team), icon: <IconUsers size={18} /> },
  ]
  const domainsPage = {
    route: domainsRoute,
    label: t(($) => $.settings.nav.domains),
    icon: <IconWorldWww size={18} />,
  }
  // The site tracker's index is exact, so it is not current on the pages under it.
  const trackingPages: WorkspaceNavPage[] = [
    {
      route: trackingRoute,
      label: t(($) => $.settings.nav.trackingInstall),
      icon: <IconCode size={18} />,
      exact: true,
    },
    {
      route: trackingIdentityRoute,
      label: t(($) => $.settings.nav.trackingIdentity),
      icon: <IconFingerprint size={18} />,
    },
    {
      route: trackingSourcesRoute,
      label: t(($) => $.settings.nav.trackingSources),
      icon: <IconPlugConnected size={18} />,
    },
  ]
  const viewingTracking = [trackingRoute, trackingIdentityRoute, trackingSourcesRoute].some(
    (route) => route.id === currentPage,
  )
  const settingsPages = [
    {
      route: aiAgentsRoute,
      label: t(($) => $.settings.nav.aiAgents),
      icon: <IconRobot size={18} />,
    },
    { route: apiKeysRoute, label: t(($) => $.settings.nav.apiKeys), icon: <IconKey size={18} /> },
    {
      route: webhooksRoute,
      label: t(($) => $.settings.nav.webhooks),
      icon: <resourceIcons.webhook size={18} />,
      visible: can(workspace, 'webhooks:manage'),
    },
    {
      route: securityRoute,
      label: t(($) => $.settings.nav.security),
      icon: <IconShieldLock size={18} />,
    },
    {
      route: auditLogRoute,
      label: t(($) => $.settings.nav.auditLog),
      icon: <IconHistory size={18} />,
      visible: can(workspace, 'audit:read'),
    },
    {
      route: privacyRoute,
      label: t(($) => $.settings.nav.privacy),
      icon: <IconLock size={18} />,
      visible: can(workspace, 'contacts:erase'),
    },
  ].filter(({ visible = true }) => visible)

  return (
    <Stack gap={0}>
      {pages.map((page) => (
        <WorkspaceNavLink key={page.route.to} workspaceId={workspaceId} page={page} />
      ))}
      <NavLink
        key={currentPage}
        label={t(($) => $.settings.nav.channels)}
        leftSection={<IconMessages size={18} />}
        defaultOpened={viewingChannel}
      >
        {zIntegrationChannel.options.map((channel) => {
          const Icon = channelIcons[channel]
          return (
            <WorkspaceNavLink
              key={channel}
              workspaceId={workspaceId}
              page={{
                route: { to: channelRoutes[channel] },
                label: t(($) => $.settings.integrations.channels[channel]),
                icon: <Icon size={18} />,
              }}
            />
          )
        })}
      </NavLink>
      <WorkspaceNavLink
        workspaceId={workspaceId}
        page={{
          route: connectionsRoute,
          label: t(($) => $.settings.connections.title),
          icon: <IconPlugConnected size={18} />,
        }}
      />
      <WorkspaceNavLink workspaceId={workspaceId} page={domainsPage} />
      <NavLink
        key={`tracking-${currentPage}`}
        label={t(($) => $.settings.nav.tracking)}
        leftSection={<IconRadar size={18} />}
        defaultOpened={viewingTracking}
      >
        {trackingPages.map((page) => (
          <WorkspaceNavLink key={page.route.to} workspaceId={workspaceId} page={page} />
        ))}
      </NavLink>
      {settingsPages.map((page) => (
        <WorkspaceNavLink key={page.route.to} workspaceId={workspaceId} page={page} />
      ))}
    </Stack>
  )
}

import { Stack } from '@mantine/core'
import {
  IconArrowLeft,
  IconHistory,
  IconKey,
  IconLock,
  IconPlugConnected,
  IconRobot,
  IconSettings,
  IconShieldLock,
  IconSpeakerphone,
  IconUsers,
  IconWorldWww,
} from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { Icon } from '../components/Icon.tsx'
import { Route as overviewRoute } from '../routes/workspaces/$workspaceId/index.tsx'
import { Route as generalRoute } from '../routes/workspaces/$workspaceId/settings/_general/index.tsx'
import { Route as adPlatformsRoute } from '../routes/workspaces/$workspaceId/settings/ad-platforms.tsx'
import { Route as aiAgentsRoute } from '../routes/workspaces/$workspaceId/settings/ai-agents.tsx'
import { Route as apiKeysRoute } from '../routes/workspaces/$workspaceId/settings/api-keys.tsx'
import { Route as auditLogRoute } from '../routes/workspaces/$workspaceId/settings/audit-log.tsx'
import { Route as dataSourcesRoute } from '../routes/workspaces/$workspaceId/settings/data-sources.tsx'
import { Route as domainsRoute } from '../routes/workspaces/$workspaceId/settings/domains.tsx'
import { Route as integrationRoute } from '../routes/workspaces/$workspaceId/settings/integrations_/$providerId.tsx'
import { Route as privacyRoute } from '../routes/workspaces/$workspaceId/settings/privacy.tsx'
import { Route as securityRoute } from '../routes/workspaces/$workspaceId/settings/security.tsx'
import { Route as sendingProvidersRoute } from '../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { Route as teamRoute } from '../routes/workspaces/$workspaceId/settings/team.tsx'
import { Route as webhooksRoute } from '../routes/workspaces/$workspaceId/settings/webhooks.tsx'
import { can } from '../utils/permissions.ts'
import { resourceIcons } from '../utils/resourceIcons.ts'
import { workspaceOptions } from '../utils/workspace.ts'
import { WorkspaceNavLink } from './WorkspaceNavLink.tsx'
import type { WorkspaceNavPage } from './WorkspaceNavLink.tsx'

export function SettingsNavbar({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const { data: workspace } = useQuery(workspaceOptions(workspaceId))

  const pages: (WorkspaceNavPage & { visible?: boolean })[] = [
    {
      route: overviewRoute,
      label: t(($) => $.settings.backToWorkspace),
      icon: <Icon icon={IconArrowLeft} />,
      exact: true,
    },
    {
      route: generalRoute,
      label: t(($) => $.settings.nav.general),
      icon: <Icon icon={IconSettings} />,
      exact: true,
    },
    { route: teamRoute, label: t(($) => $.settings.nav.team), icon: <Icon icon={IconUsers} /> },
    {
      route: sendingProvidersRoute,
      label: t(($) => $.settings.sendingProviders.title),
      icon: <Icon icon={IconPlugConnected} />,
    },
    {
      route: domainsRoute,
      label: t(($) => $.settings.nav.domains),
      icon: <Icon icon={IconWorldWww} />,
    },
    {
      route: dataSourcesRoute,
      label: t(($) => $.settings.dataSources.title),
      icon: <Icon icon={resourceIcons.dataSource} />,
      // The page of a service leads back here until the Integrations section exists (ADR 0422).
      covers: integrationRoute,
    },
    {
      route: adPlatformsRoute,
      label: t(($) => $.settings.adPlatforms.title),
      icon: <Icon icon={IconSpeakerphone} />,
    },
    {
      route: aiAgentsRoute,
      label: t(($) => $.settings.nav.aiAgents),
      icon: <Icon icon={IconRobot} />,
    },
    { route: apiKeysRoute, label: t(($) => $.settings.nav.apiKeys), icon: <Icon icon={IconKey} /> },
    {
      route: webhooksRoute,
      label: t(($) => $.settings.nav.webhooks),
      icon: <Icon icon={resourceIcons.webhook} />,
      visible: can(workspace, 'webhooks:manage'),
    },
    {
      route: securityRoute,
      label: t(($) => $.settings.nav.security),
      icon: <Icon icon={IconShieldLock} />,
    },
    {
      route: auditLogRoute,
      label: t(($) => $.settings.nav.auditLog),
      icon: <Icon icon={IconHistory} />,
      visible: can(workspace, 'audit:read'),
    },
    {
      route: privacyRoute,
      label: t(($) => $.settings.nav.privacy),
      icon: <Icon icon={IconLock} />,
    },
  ]

  return (
    <Stack gap={0}>
      {pages
        .filter(({ visible = true }) => visible)
        .map((page) => (
          <WorkspaceNavLink key={page.route.to} workspaceId={workspaceId} page={page} />
        ))}
    </Stack>
  )
}

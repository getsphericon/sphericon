import { Stack, Text } from '@mantine/core'
import {
  IconAdjustments,
  IconApps,
  IconArrowLeft,
  IconHash,
  IconHistory,
  IconKey,
  IconLock,
  IconPlugConnected,
  IconRobot,
  IconSettings,
  IconShieldLock,
  IconUsers,
  IconWorldWww,
} from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useId } from 'react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../components/Icon.tsx'
import { Route as overviewRoute } from '../routes/workspaces/$workspaceId/index.tsx'
import { Route as generalRoute } from '../routes/workspaces/$workspaceId/settings/_general/index.tsx'
import { Route as aiAgentsRoute } from '../routes/workspaces/$workspaceId/settings/ai-agents.tsx'
import { Route as apiKeysRoute } from '../routes/workspaces/$workspaceId/settings/api-keys.tsx'
import { Route as auditLogRoute } from '../routes/workspaces/$workspaceId/settings/audit-log.tsx'
import { Route as dataSourcesRoute } from '../routes/workspaces/$workspaceId/settings/data-sources.tsx'
import { Route as domainsRoute } from '../routes/workspaces/$workspaceId/settings/domains.tsx'
import { Route as integrationsRoute } from '../routes/workspaces/$workspaceId/settings/integrations.tsx'
import { Route as privacyRoute } from '../routes/workspaces/$workspaceId/settings/privacy.tsx'
import { Route as securityRoute } from '../routes/workspaces/$workspaceId/settings/security.tsx'
import { Route as sendingProvidersRoute } from '../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { Route as sendingRulesRoute } from '../routes/workspaces/$workspaceId/settings/sending-rules.tsx'
import { Route as teamRoute } from '../routes/workspaces/$workspaceId/settings/team.tsx'
import { Route as topicsRoute } from '../routes/workspaces/$workspaceId/settings/topics.tsx'
import { Route as webhooksRoute } from '../routes/workspaces/$workspaceId/settings/webhooks.tsx'
import { can } from '../utils/permissions.ts'
import { resourceIcons } from '../utils/resourceIcons.ts'
import { workspaceOptions } from '../utils/workspace.ts'
import { WorkspaceNavLink } from './WorkspaceNavLink.tsx'
import type { WorkspaceNavPage } from './WorkspaceNavLink.tsx'

// SettingsNavbar is the sidebar of the settings: the way back, then the pages under their headings
// (ADR 0423). A page the person may not open is left out.
export function SettingsNavbar({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const { data: workspace } = useQuery(workspaceOptions(workspaceId))

  const groups: { label: string; pages: (WorkspaceNavPage & { visible?: boolean })[] }[] = [
    {
      label: t(($) => $.settings.groups.workspace),
      pages: [
        {
          route: generalRoute,
          label: t(($) => $.settings.nav.general),
          icon: <Icon icon={IconSettings} />,
          exact: true,
        },
        {
          route: teamRoute,
          label: t(($) => $.settings.nav.team),
          icon: <Icon icon={IconUsers} />,
        },
        {
          route: securityRoute,
          label: t(($) => $.settings.nav.security),
          icon: <Icon icon={IconShieldLock} />,
        },
        {
          route: privacyRoute,
          label: t(($) => $.settings.nav.privacy),
          icon: <Icon icon={IconLock} />,
        },
        {
          route: auditLogRoute,
          label: t(($) => $.settings.nav.auditLog),
          icon: <Icon icon={IconHistory} />,
          visible: can(workspace, 'audit:read'),
        },
      ],
    },
    {
      label: t(($) => $.settings.groups.sending),
      pages: [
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
          route: sendingRulesRoute,
          label: t(($) => $.settings.sendingRules.title),
          icon: <Icon icon={IconAdjustments} />,
        },
        {
          route: topicsRoute,
          label: t(($) => $.nav.topics),
          icon: <Icon icon={IconHash} />,
        },
      ],
    },
    {
      label: t(($) => $.settings.groups.connect),
      pages: [
        {
          route: dataSourcesRoute,
          label: t(($) => $.settings.dataSources.title),
          icon: <Icon icon={resourceIcons.dataSource} />,
        },
        {
          route: integrationsRoute,
          label: t(($) => $.settings.outsideServices.title),
          icon: <Icon icon={IconApps} />,
        },
        {
          route: aiAgentsRoute,
          label: t(($) => $.settings.nav.aiAgents),
          icon: <Icon icon={IconRobot} />,
        },
        {
          route: apiKeysRoute,
          label: t(($) => $.settings.nav.apiKeys),
          icon: <Icon icon={IconKey} />,
        },
        {
          route: webhooksRoute,
          label: t(($) => $.settings.nav.webhooks),
          icon: <Icon icon={resourceIcons.webhook} />,
          visible: can(workspace, 'webhooks:manage'),
        },
      ],
    },
  ]

  return (
    <Stack gap={0}>
      <WorkspaceNavLink
        workspaceId={workspaceId}
        page={{
          route: overviewRoute,
          label: t(($) => $.settings.backToWorkspace),
          icon: <Icon icon={IconArrowLeft} />,
          exact: true,
        }}
      />
      {groups.map(({ label, pages }) => (
        <NavSection key={label} workspaceId={workspaceId} label={label} pages={pages} />
      ))}
    </Stack>
  )
}

// A heading and the pages under it, named for it to a screen reader too.
function NavSection({
  workspaceId,
  label,
  pages,
}: {
  workspaceId: string
  label: string
  pages: (WorkspaceNavPage & { visible?: boolean })[]
}) {
  const headingId = useId()
  return (
    <Stack gap={0} component="section" aria-labelledby={headingId}>
      <Text id={headingId} size="xs" fw="bold" c="dimmed" px="sm" pt="md" pb={4}>
        {label}
      </Text>
      {pages
        .filter(({ visible = true }) => visible)
        .map((page) => (
          <WorkspaceNavLink key={page.route.to} workspaceId={workspaceId} page={page} />
        ))}
    </Stack>
  )
}

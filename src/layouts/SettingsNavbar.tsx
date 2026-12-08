import { Stack } from '@mantine/core'
import {
  IconArrowLeft,
  IconHistory,
  IconKey,
  IconLock,
  IconRadar,
  IconRobot,
  IconSettings,
  IconShieldLock,
  IconUsers,
  IconWorldWww,
} from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { Route as overviewRoute } from '../routes/workspaces/$workspaceId/index.tsx'
import { Route as aiAgentsRoute } from '../routes/workspaces/$workspaceId/settings/ai-agents.tsx'
import { Route as apiKeysRoute } from '../routes/workspaces/$workspaceId/settings/api-keys.tsx'
import { Route as auditLogRoute } from '../routes/workspaces/$workspaceId/settings/audit-log.tsx'
import { Route as domainsRoute } from '../routes/workspaces/$workspaceId/settings/domains.tsx'
import { Route as emailRoute } from '../routes/workspaces/$workspaceId/settings/email.tsx'
import { Route as generalRoute } from '../routes/workspaces/$workspaceId/settings/index.tsx'
import { Route as privacyRoute } from '../routes/workspaces/$workspaceId/settings/privacy.tsx'
import { Route as securityRoute } from '../routes/workspaces/$workspaceId/settings/security.tsx'
import { Route as smsRoute } from '../routes/workspaces/$workspaceId/settings/sms.tsx'
import { Route as teamRoute } from '../routes/workspaces/$workspaceId/settings/team.tsx'
import { Route as telegramRoute } from '../routes/workspaces/$workspaceId/settings/telegram.tsx'
import { Route as trackingRoute } from '../routes/workspaces/$workspaceId/settings/tracking.tsx'
import { Route as webhooksRoute } from '../routes/workspaces/$workspaceId/settings/webhooks.tsx'
import { channelIcons } from '../utils/channelIcons.ts'
import { can } from '../utils/permissions.ts'
import { resourceIcons } from '../utils/resourceIcons.ts'
import { workspaceOptions } from '../utils/workspace.ts'
import { WorkspaceNavLink } from './WorkspaceNavLink.tsx'
import type { WorkspaceNavPage } from './WorkspaceNavLink.tsx'

// SettingsNavbar is the sidebar of the workspace settings area: a way back to the workspace plus
// one link per settings page. It is flat, and its order is that of first setup (ADR 0220): what the
// first sent email needs, in the Setup checklist's order (an Integration, then a Sending domain),
// then what connects the Workspace to the site and to agents and tools, then control. Each Channel
// with settings is an entry of its own. General is the area's index, so it is current only on
// itself.
export function SettingsNavbar({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const { data: workspace } = useQuery(workspaceOptions(workspaceId))

  // The Audit log, Webhooks and Privacy requests are offered only to a member who holds their
  // Permission; the API refuses everyone else.
  const pages: (WorkspaceNavPage & { visible?: boolean })[] = [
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
    {
      route: emailRoute,
      label: t(($) => $.settings.integrations.channels.email),
      icon: <channelIcons.email size={18} />,
    },
    {
      route: domainsRoute,
      label: t(($) => $.settings.nav.domains),
      icon: <IconWorldWww size={18} />,
    },
    {
      route: smsRoute,
      label: t(($) => $.settings.integrations.channels.sms),
      icon: <channelIcons.sms size={18} />,
    },
    {
      route: telegramRoute,
      label: t(($) => $.settings.integrations.channels.telegram),
      icon: <channelIcons.telegram size={18} />,
    },
    {
      route: trackingRoute,
      label: t(($) => $.settings.nav.tracking),
      icon: <IconRadar size={18} />,
    },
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

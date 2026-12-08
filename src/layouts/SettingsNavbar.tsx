import { Stack } from '@mantine/core'
import {
  IconArrowLeft,
  IconHistory,
  IconKey,
  IconLock,
  IconMessages,
  IconRadar,
  IconRobot,
  IconSettings,
  IconShieldLock,
  IconUsers,
} from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { Route as overviewRoute } from '../routes/workspaces/$workspaceId/index.tsx'
import { Route as apiKeysRoute } from '../routes/workspaces/$workspaceId/settings/api-keys.tsx'
import { Route as auditLogRoute } from '../routes/workspaces/$workspaceId/settings/audit-log.tsx'
import { Route as channelsRoute } from '../routes/workspaces/$workspaceId/settings/channels/index.tsx'
import { Route as generalRoute } from '../routes/workspaces/$workspaceId/settings/index.tsx'
import { Route as mcpRoute } from '../routes/workspaces/$workspaceId/settings/mcp.tsx'
import { Route as privacyRoute } from '../routes/workspaces/$workspaceId/settings/privacy.tsx'
import { Route as securityRoute } from '../routes/workspaces/$workspaceId/settings/security.tsx'
import { Route as teamRoute } from '../routes/workspaces/$workspaceId/settings/team.tsx'
import { Route as trackingRoute } from '../routes/workspaces/$workspaceId/settings/tracking.tsx'
import { Route as webhooksRoute } from '../routes/workspaces/$workspaceId/settings/webhooks.tsx'
import { can } from '../utils/permissions.ts'
import { resourceIcons } from '../utils/resourceIcons.ts'
import { workspaceOptions } from '../utils/workspace.ts'
import { WorkspaceNavLink } from './WorkspaceNavLink.tsx'
import type { WorkspaceNavPage } from './WorkspaceNavLink.tsx'

// SettingsNavbar is the sidebar of the workspace settings area: a way back to the
// workspace plus one link per settings page. General is the area's index, so it is
// current only on itself.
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
      route: trackingRoute,
      label: t(($) => $.settings.nav.tracking),
      icon: <IconRadar size={18} />,
    },
    { route: channelsRoute, label: t(($) => $.nav.channels), icon: <IconMessages size={18} /> },
    { route: apiKeysRoute, label: t(($) => $.settings.nav.apiKeys), icon: <IconKey size={18} /> },
    {
      route: webhooksRoute,
      label: t(($) => $.settings.nav.webhooks),
      icon: <resourceIcons.webhook size={18} />,
      visible: can(workspace, 'webhooks:manage'),
    },
    { route: mcpRoute, label: t(($) => $.settings.nav.mcp), icon: <IconRobot size={18} /> },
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

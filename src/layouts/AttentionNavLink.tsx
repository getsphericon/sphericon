import { Badge } from '@mantine/core'
import { IconAlertCircle } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../components/Icon.tsx'
import { useAttentionCount } from '../hooks/useAttentionRows.ts'
import { Route as attentionRoute } from '../routes/workspaces/$workspaceId/attention.tsx'
import { WorkspaceNavLink } from './WorkspaceNavLink.tsx'

// AttentionBadge is how many rows Needs attention holds, in one yellow badge whatever their severity,
// and nothing while it holds none (ADR 0275).
function AttentionBadge({ workspaceId }: { workspaceId: string }) {
  const count = useAttentionCount(workspaceId)
  return count === 0 ? null : (
    <Badge color="yellow" autoContrast>
      {count}
    </Badge>
  )
}

// AttentionNavLink is the sidebar's entry of Needs attention, at its foot above the settings
// (ADR 0219): a state of the whole Workspace stands apart from the sections where work is done.
export function AttentionNavLink({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  return (
    <WorkspaceNavLink
      workspaceId={workspaceId}
      page={{
        route: attentionRoute,
        label: t(($) => $.attention.title),
        icon: <Icon icon={IconAlertCircle} />,
        rightSection: <AttentionBadge workspaceId={workspaceId} />,
      }}
    />
  )
}

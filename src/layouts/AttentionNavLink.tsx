import { Badge } from '@mantine/core'
import { IconAlertCircle } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { attentionRowsOptions } from '../hooks/useAttentionRows.ts'
import { Route as attentionRoute } from '../routes/workspaces/$workspaceId/attention.tsx'
import { WorkspaceNavLink } from './WorkspaceNavLink.tsx'

// AttentionBadge is how many rows Needs attention holds, in a neutral badge whatever their
// severity, and nothing while it holds none (ADR 0209). A plain query rather than a boundary: the
// navigation stays mounted from page to page, so a read that failed or is still loading shows no
// badge and holds nothing back, and the next read the page or a later visit makes brings it in.
// The badge shows only on a successful read: TanStack Query keeps the last rows when a read
// again fails, and their count would then be stale.
function AttentionBadge({ workspaceId }: { workspaceId: string }) {
  const { data: rows = [], isSuccess } = useQuery(attentionRowsOptions(workspaceId))
  return !isSuccess || rows.length === 0 ? null : (
    <Badge variant="light" color="gray">
      {rows.length}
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
        icon: <IconAlertCircle size={18} />,
        rightSection: <AttentionBadge workspaceId={workspaceId} />,
      }}
    />
  )
}

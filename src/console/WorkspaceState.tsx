import { Badge, Group } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { StatusIndicator } from '../components/StatusIndicator.tsx'
import type { StaffWorkspaceResource } from '../generated/staffee-orval/models.ts'

// A Workspace's state: suspended or active, and whether it is warned or exempt, on the list and
// beside the name on its page.
export function WorkspaceState({
  record,
}: {
  record: Pick<StaffWorkspaceResource, 'suspension' | 'warned' | 'exempt'>
}) {
  const { t } = useTranslation()
  return (
    <Group gap="xs">
      {record.suspension ? (
        <StatusIndicator type="error">{t(($) => $.console.workspaces.suspended)}</StatusIndicator>
      ) : (
        <StatusIndicator type="success">{t(($) => $.console.workspaces.active)}</StatusIndicator>
      )}
      {record.warned ? (
        <StatusIndicator type="warning">{t(($) => $.console.workspaces.warned)}</StatusIndicator>
      ) : null}
      {record.exempt ? (
        <Badge color="grape" variant="light">
          {t(($) => $.console.workspaces.exempt)}
        </Badge>
      ) : null}
    </Group>
  )
}

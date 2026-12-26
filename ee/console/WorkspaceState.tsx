import { Badge, Group } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { StatusIndicator } from '#core/components/StatusIndicator.tsx'

import type { StaffWorkspaceResource } from './generated/staffee-orval/models.ts'

export function SuspensionStatus({ suspended }: { suspended: boolean }) {
  const { t } = useTranslation('edition')
  return suspended ? (
    <StatusIndicator type="error">{t(($) => $.workspaces.suspended)}</StatusIndicator>
  ) : (
    <StatusIndicator type="success">{t(($) => $.workspaces.active)}</StatusIndicator>
  )
}

// A Workspace's state: suspended or active, and whether it is warned or exempt, on the list and
// beside the name on its page.
export function WorkspaceState({
  record,
}: {
  record: Pick<StaffWorkspaceResource, 'suspension' | 'warned' | 'exempt'>
}) {
  const { t } = useTranslation('edition')
  return (
    <Group gap="xs">
      <SuspensionStatus suspended={Boolean(record.suspension)} />
      {record.warned ? (
        <StatusIndicator type="warning">{t(($) => $.workspaces.warned)}</StatusIndicator>
      ) : null}
      {record.exempt ? (
        <Badge color="grape" variant="light">
          {t(($) => $.workspaces.exempt)}
        </Badge>
      ) : null}
    </Group>
  )
}

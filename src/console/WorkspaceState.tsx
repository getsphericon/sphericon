import { Badge, Group } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { StaffWorkspaceResource } from '../generated/staffee-orval/models.ts'

// A Workspace's state: suspended or active, and whether it is warned or exempt, on the list and
// on its page's status line.
export function WorkspaceState({
  record,
}: {
  record: Pick<StaffWorkspaceResource, 'suspension' | 'warned' | 'exempt'>
}) {
  const { t } = useTranslation()
  return (
    <Group gap="xs">
      {record.suspension ? (
        <Badge color="red" variant="light">
          {t(($) => $.console.workspaces.suspended)}
        </Badge>
      ) : (
        <Badge color="green" variant="light">
          {t(($) => $.console.workspaces.active)}
        </Badge>
      )}
      {record.warned ? (
        <Badge color="yellow" variant="light">
          {t(($) => $.console.workspaces.warned)}
        </Badge>
      ) : null}
      {record.exempt ? (
        <Badge color="grape" variant="light">
          {t(($) => $.console.workspaces.exempt)}
        </Badge>
      ) : null}
    </Group>
  )
}

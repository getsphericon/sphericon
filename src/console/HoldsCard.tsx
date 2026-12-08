import { Card, EmptyState, Stack, Title } from '@mantine/core'
import type { QueryKey } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../components/DataTable.tsx'
import type { StaffHold } from '../generated/staffee/types.gen.ts'
import { formatDateTime } from './format.ts'

// A Workspace's active Staff holds, read only: what the Staff member needs to answer a
// support question. The list arrives with the Workspace and holds no lapsed hold.
export function HoldsCard({
  holds,
  refreshQueryKey,
}: {
  holds: StaffHold[]
  refreshQueryKey: QueryKey
}) {
  const { t } = useTranslation()

  return (
    <Card withBorder>
      <Stack>
        <Title order={4}>{t(($) => $.console.workspace.holds.title)}</Title>
        <DataTable
          refreshQueryKey={refreshQueryKey}
          rowClick="none"
          tableLayout="auto"
          textOverflow="wrap"
          data={holds}
          getRowId={(hold) => hold.key}
          emptyState={<EmptyState title={t(($) => $.console.workspace.holds.empty)} />}
          columns={[
            { accessorKey: 'key', header: t(($) => $.console.workspace.holds.key) },
            { accessorKey: 'reasonCode', header: t(($) => $.console.workspace.holds.reasonCode) },
            { accessorKey: 'message', header: t(($) => $.console.workspace.holds.message) },
            {
              id: 'createdAt',
              header: t(($) => $.console.workspace.holds.since),
              cell: ({ row: { original: hold } }) => formatDateTime(hold.createdAt),
            },
            {
              id: 'expiresAt',
              header: t(($) => $.console.workspace.holds.expires),
              cell: ({ row: { original: hold } }) => formatDateTime(hold.expiresAt),
            },
            { accessorKey: 'setBy', header: t(($) => $.console.workspace.holds.setBy) },
          ]}
        />
      </Stack>
    </Card>
  )
}

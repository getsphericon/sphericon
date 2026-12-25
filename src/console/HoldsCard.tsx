import { Button, Card, EmptyState, Menu, Modal, Stack } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import type { QueryKey } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../components/DataTable.tsx'
import { PageHeader } from '../components/PageHeader.tsx'
import { RowActionsMenu } from '../components/RowActionsMenu.tsx'
import type { StaffHold } from '../generated/staffee-orval/models.ts'
import { useStaffWorkspacesClearHold } from '../generated/staffee-orval/staffmember-workspaces/staffmember-workspaces.ts'
import { useConfirmation } from '../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'
import { formatDateTime } from './format.ts'
import { HoldForm } from './HoldForm.tsx'
import { useChangeNotice } from './useChangeNotice.ts'

// The Workspace detail lists active holds and offers the setter permission-controlled actions.
export function HoldsCard({
  workspaceId,
  canManage,
  holds,
  refreshQueryKey,
}: {
  workspaceId: string
  canManage: boolean
  holds: StaffHold[]
  refreshQueryKey: QueryKey
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const [selected, setSelected] = useState<StaffHold | null>(null)
  const ask = useConfirmation()
  const [opened, { open, close }] = useDisclosure(false)
  const cleared = useChangeNotice(
    t(($) => $.console.workspace.holds.cleared),
    t(($) => $.console.workspace.holds.unchanged),
  )
  const clearing = useStaffWorkspacesClearHold({
    mutation: {
      onSuccess: cleared,
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.console.workspace.holds.clearError),
        ),
    },
  })

  function edit(hold: StaffHold | null) {
    setSelected(hold)
    open()
  }

  function clear(key: string) {
    ask({
      title: t(($) => $.console.workspace.holds.clear),
      name: key,
      description: t(($) => $.console.workspace.holds.clearDescription),
      confirmLabel: t(($) => $.console.workspace.holds.clear),
      onConfirm: () => clearing.mutate({ workspaceId, holdKey: key }),
    })
  }

  return (
    <Card withBorder>
      <Stack>
        <PageHeader
          order={2}
          title={t(($) => $.console.workspace.holds.title)}
          rightSection={
            canManage && (
              <Button variant="default" onClick={() => edit(null)}>
                {t(($) => $.console.workspace.holds.add)}
              </Button>
            )
          }
        />
        <DataTable
          refreshQueryKey={refreshQueryKey}
          rowClick="none"
          data={holds}
          // The pending deletion's Hold has no id; its key names it.
          getRowId={(hold) => hold.id ?? hold.key}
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
            ...(canManage
              ? [
                  {
                    id: 'actions',
                    header: t(($) => $.table.actions),
                    meta: { type: 'actions' as const },
                    cell: ({ row: { original: hold } }: { row: { original: StaffHold } }) =>
                      hold.setByCurrentStaff && (
                        <RowActionsMenu>
                          <Menu.Item onClick={() => edit(hold)}>
                            {t(($) => $.console.workspace.holds.renew)}
                          </Menu.Item>
                          <Menu.Item onClick={() => clear(hold.key)}>
                            {t(($) => $.console.workspace.holds.clear)}
                          </Menu.Item>
                        </RowActionsMenu>
                      ),
                  },
                ]
              : []),
          ]}
        />
        {canManage && (
          <Modal
            opened={opened}
            onClose={close}
            title={
              selected
                ? t(($) => $.console.workspace.holds.renew)
                : t(($) => $.console.workspace.holds.add)
            }
          >
            {opened && <HoldForm workspaceId={workspaceId} hold={selected} onClose={close} />}
          </Modal>
        )}
      </Stack>
    </Card>
  )
}

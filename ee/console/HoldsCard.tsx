import { Button, Card, EmptyState, Menu, Modal, Stack } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import type { QueryKey } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTable } from '#core/components/DataTable.tsx'
import { PageHeader } from '#core/components/PageHeader.tsx'
import { RowActionsMenu } from '#core/components/RowActionsMenu.tsx'
import { formatDateTime } from '#core/console/format.ts'
import { useChangeNotice } from '#core/console/useChangeNotice.ts'
import { useConfirmation } from '#core/hooks/useConfirmation.tsx'
import { useMutationFeedback } from '#core/hooks/useMutationFeedback.ts'

import type { StaffHold } from './generated/staffee-orval/models.ts'
import { useStaffWorkspacesClearHold } from './generated/staffee-orval/staffmember-workspaces/staffmember-workspaces.ts'
import { HoldForm } from './HoldForm.tsx'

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

  const { t } = useTranslation('edition')
  const [selected, setSelected] = useState<StaffHold | null>(null)
  const ask = useConfirmation()
  const [opened, { open, close }] = useDisclosure(false)
  const cleared = useChangeNotice(
    t(($) => $.workspace.holds.cleared),
    t(($) => $.workspace.holds.unchanged),
  )
  const clearing = useStaffWorkspacesClearHold({
    mutation: {
      onSuccess: cleared,
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.workspace.holds.clearError),
        ),
    },
  })

  function edit(hold: StaffHold | null) {
    setSelected(hold)
    open()
  }

  function clear(key: string) {
    ask({
      title: t(($) => $.workspace.holds.clear),
      name: key,
      description: t(($) => $.workspace.holds.clearDescription),
      confirmLabel: t(($) => $.workspace.holds.clear),
      onConfirm: () => clearing.mutate({ workspaceId, holdKey: key }),
    })
  }

  return (
    <Card withBorder>
      <Stack>
        <PageHeader
          order={2}
          title={t(($) => $.workspace.holds.title)}
          rightSection={
            canManage && (
              <Button variant="default" onClick={() => edit(null)}>
                {t(($) => $.workspace.holds.add)}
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
          emptyState={<EmptyState title={t(($) => $.workspace.holds.empty)} />}
          columns={[
            { accessorKey: 'key', header: t(($) => $.workspace.holds.key) },
            { accessorKey: 'reasonCode', header: t(($) => $.workspace.holds.reasonCode) },
            { accessorKey: 'message', header: t(($) => $.workspace.holds.message) },
            {
              id: 'createdAt',
              header: t(($) => $.workspace.holds.since),
              cell: ({ row: { original: hold } }) => formatDateTime(hold.createdAt),
            },
            {
              id: 'expiresAt',
              header: t(($) => $.workspace.holds.expires),
              cell: ({ row: { original: hold } }) => formatDateTime(hold.expiresAt),
            },
            { accessorKey: 'setBy', header: t(($) => $.workspace.holds.setBy) },
            ...(canManage
              ? [
                  {
                    id: 'actions',
                    header: t(($) => $.table.actions, { ns: 'translation' }),
                    meta: { type: 'actions' as const },
                    cell: ({ row: { original: hold } }: { row: { original: StaffHold } }) =>
                      hold.setByCurrentStaff && (
                        <RowActionsMenu>
                          <Menu.Item onClick={() => edit(hold)}>
                            {t(($) => $.workspace.holds.renew)}
                          </Menu.Item>
                          <Menu.Item onClick={() => clear(hold.key)}>
                            {t(($) => $.workspace.holds.clear)}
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
            title={selected ? t(($) => $.workspace.holds.renew) : t(($) => $.workspace.holds.add)}
          >
            {opened && <HoldForm workspaceId={workspaceId} hold={selected} onClose={close} />}
          </Modal>
        )}
      </Stack>
    </Card>
  )
}

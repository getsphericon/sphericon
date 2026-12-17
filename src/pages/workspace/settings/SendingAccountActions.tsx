import { Menu, Modal } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconEye, IconPencil, IconPlug } from '@tabler/icons-react'
import { useMutation } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { RowActionsMenu } from '../../../components/RowActionsMenu.tsx'
import { siteConnectionsCheckMutation } from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { ConnectionResource } from '../../../generated/site/types.gen.ts'
import { ConnectionCheckModal, ConnectionUsesDialog, EditConnectionForm } from './connections.tsx'

export function SendingAccountActions({
  workspaceId,
  connection,
  canManage,
}: {
  workspaceId: string
  connection: ConnectionResource
  canManage: boolean
}) {
  const { t } = useTranslation()
  const [reviewing, review] = useDisclosure()
  const [editing, edit] = useDisclosure()
  const [checking, checkDialog] = useDisclosure()
  const check = useMutation(siteConnectionsCheckMutation())
  const runCheck = () => check.mutate({ path: { workspaceId, id: connection.id } })
  function closeCheck() {
    checkDialog.close()
    check.reset()
  }

  return (
    <>
      <RowActionsMenu>
        {canManage && (
          <>
            <Menu.Item leftSection={<IconPencil size={16} />} onClick={edit.open}>
              {t(($) => $.settings.connections.edit)}
            </Menu.Item>
            <Menu.Item
              leftSection={<IconPlug size={16} />}
              onClick={() => {
                checkDialog.open()
                runCheck()
              }}
            >
              {t(($) => $.settings.connections.test)}
            </Menu.Item>
          </>
        )}
        <Menu.Item leftSection={<IconEye size={16} />} onClick={review.open}>
          {t(($) => $.settings.connections.reviewUses)}
        </Menu.Item>
      </RowActionsMenu>
      {reviewing && (
        <ConnectionUsesDialog
          workspaceId={workspaceId}
          connection={connection}
          canManage={canManage}
          onClose={review.close}
        />
      )}
      {editing && canManage && (
        <Modal opened onClose={edit.close} title={t(($) => $.settings.connections.edit)}>
          <EditConnectionForm workspaceId={workspaceId} record={connection} onDone={edit.close} />
        </Modal>
      )}
      {checking && canManage && (
        <ConnectionCheckModal
          record={connection}
          pending={check.isPending}
          failed={check.isError}
          report={check.data}
          onClose={closeCheck}
          onRetry={runCheck}
          onEdit={edit.open}
        />
      )}
    </>
  )
}

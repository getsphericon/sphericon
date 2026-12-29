import { Menu, Modal } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import {
  IconEye,
  IconPencil,
  IconPlayerPause,
  IconPlayerPlay,
  IconPlug,
  IconPlugOff,
} from '@tabler/icons-react'
import { useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../../../components/Icon.tsx'
import { ResourceActionsMenu } from '../../../../components/ResourceActionsMenu.tsx'
import { RowActionsMenu } from '../../../../components/RowActionsMenu.tsx'
import { ProviderSetup } from '../../../../generated/site-orval/models.ts'
import type {
  ConnectionResource,
  SiteIntegrationResource,
} from '../../../../generated/site-orval/models.ts'
import { getSiteConnectionsCheckQueryKey } from '../../../../generated/site-orval/site-connections/site-connections.ts'
import { useProviderEntry } from '../../../../hooks/useProviderEntry.ts'
import { ConnectionCheckModal, EditConnectionForm } from './ConnectionForms.tsx'
import { ConnectionUsesDialog } from './ConnectionUsesDialog.tsx'
import type { ConnectionUseAction } from './ConnectionUsesDialog.tsx'

export function ConnectionActions({
  workspaceId,
  connection,
  senders,
  canManage,
  menuLabel,
  accessOnPage = false,
  canCheck = true,
  onReauthorize,
  onDelete,
}: {
  workspaceId: string
  connection: ConnectionResource
  // The account's own senders, where the Connection sends.
  senders?: SiteIntegrationResource[]
  canManage: boolean
  // The label of a page header's menu button (a ResourceActionsMenu); a row's menu has none.
  menuLabel?: string
  accessOnPage?: boolean
  canCheck?: boolean
  onReauthorize?: () => void
  onDelete?: () => void
}) {
  const { t } = useTranslation()
  const [action, setAction] = useState<ConnectionUseAction>()
  const [editing, edit] = useDisclosure()
  const [checking, checkDialog] = useDisclosure()
  const entry = useProviderEntry(workspaceId, connection.providerId)
  const queryClient = useQueryClient()

  const items = (
    <>
      {canManage && !accessOnPage && (
        <>
          <Menu.Item leftSection={<Icon icon={IconPencil} />} onClick={edit.open}>
            {t(($) => $.settings.connections.edit)}
          </Menu.Item>
          {canCheck && (
            <Menu.Item
              leftSection={<Icon icon={IconPlug} />}
              onClick={() => {
                // A check still running may have left before new credentials were saved: the
                // dialog asks anew rather than wait for it.
                void queryClient.cancelQueries({
                  queryKey: getSiteConnectionsCheckQueryKey(workspaceId, connection.id),
                })
                checkDialog.open()
              }}
            >
              {t(($) => $.settings.connections.test)}
            </Menu.Item>
          )}
        </>
      )}
      <Menu.Item leftSection={<Icon icon={IconEye} />} onClick={() => setAction('review')}>
        {t(($) => $.settings.connections.reviewUses)}
      </Menu.Item>
      {canManage && connection.canSetPause && (
        <Menu.Item
          leftSection={
            connection.paused ? <Icon icon={IconPlayerPlay} /> : <Icon icon={IconPlayerPause} />
          }
          onClick={() => setAction(connection.paused ? 'resume' : 'pause')}
        >
          {connection.paused
            ? t(($) => $.settings.connections.resume)
            : t(($) => $.settings.connections.pause)}
        </Menu.Item>
      )}
      {canManage && entry?.setup === ProviderSetup.oauth && connection.canChangeAuthorization && (
        <Menu.Item leftSection={<Icon icon={IconPlugOff} />} onClick={() => setAction('revoke')}>
          {t(($) => $.settings.connectionOAuth.revoke)}
        </Menu.Item>
      )}
    </>
  )
  return (
    <>
      {menuLabel ? (
        <ResourceActionsMenu label={menuLabel}>{items}</ResourceActionsMenu>
      ) : (
        <RowActionsMenu>{items}</RowActionsMenu>
      )}
      {action && (
        <ConnectionUsesDialog
          workspaceId={workspaceId}
          connection={connection}
          canManage={canManage}
          action={action}
          onClose={() => setAction(undefined)}
          onDelete={onDelete}
        />
      )}
      {editing && canManage && (
        <Modal opened onClose={edit.close} title={t(($) => $.settings.connections.edit)}>
          <EditConnectionForm workspaceId={workspaceId} record={connection} onDone={edit.close} />
        </Modal>
      )}
      {checking && canManage && (
        <ConnectionCheckModal
          workspaceId={workspaceId}
          record={connection}
          senders={senders}
          onClose={checkDialog.close}
          onEdit={edit.open}
          onReauthorize={onReauthorize}
        />
      )}
    </>
  )
}

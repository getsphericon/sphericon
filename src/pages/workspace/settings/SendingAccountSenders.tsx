import { Button, EmptyState, Menu } from '@mantine/core'
import { IconAdjustments, IconKey, IconPlus, IconStar, IconTrash } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../../components/DataTable.tsx'
import { AddButtonLink } from '../../../components/PageHeader.tsx'
import { AnchorLink, ButtonLink, MenuItemLink } from '../../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../../components/RowActionsMenu.tsx'
import { sendingProviderTile } from '../../../components/sending-setup/providerSetup.ts'
import { siteIntegrationsListOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import type {
  IntegrationChannel,
  SiteIntegrationResource,
} from '../../../generated/site/types.gen.ts'
import { Route as newSenderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/accounts/$connectionId_/senders/new.tsx'
import { Route as senderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/senders/$senderId.tsx'
import { Route as editSenderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/senders/$senderId_/edit.tsx'
import { ProviderLimitModal } from '../ProviderLimitModal.tsx'
import { useSenderActions } from '../useSenderActions.ts'
import { accountSenders } from './accountSenders.ts'
import { RowButton } from '../../../components/RowLink.tsx'
import { SendingAccountSection } from './SendingAccountSection.tsx'
import type { SendingAccountSectionProps } from './SendingAccountSection.tsx'

// The account's senders with their Channel and default.
// PROTOTYPE: `onAdd` adds a sender in the prototype's modal instead of today's page.
export function SendingAccountSenders({
  workspace,
  connection,
  provider,
  canManage,
  onAdd,
  onOpen,
}: SendingAccountSectionProps & {
  onAdd?: (() => void) | undefined
  onOpen?: ((record: SiteIntegrationResource) => void) | undefined
}) {
  const { t } = useTranslation()
  const listOptions = siteIntegrationsListOptions({ path: { workspaceId: workspace.id } })
  const { data: all } = useSuspenseQuery(listOptions)
  const rows = accountSenders(all, connection.id)
  const [limits, setLimits] = useState<SiteIntegrationResource | null>(null)
  const { makeDefault, deleteIntegration } = useSenderActions(workspace.id)
  const tile = provider && sendingProviderTile(provider)
  const channelLabels: Record<IntegrationChannel, string> = {
    email: t(($) => $.settings.integrations.channels.email),
    sms: t(($) => $.settings.integrations.channels.sms),
    telegram: t(($) => $.settings.integrations.channels.telegram),
  }
  const params = { workspaceId: workspace.id, connectionId: connection.id }
  const canAdd = canManage && tile !== undefined && !connection.paused
  return (
    <SendingAccountSection
      title={t(($) => $.settings.sendingProviders.account.sendersHeading)}
      actions={
        canAdd &&
        rows.length > 0 &&
        (onAdd ? (
          <Button variant="default" leftSection={<IconPlus size={16} />} onClick={onAdd}>
            {t(($) => $.settings.sendingProviders.addSender)}
          </Button>
        ) : (
          <AddButtonLink
            label={t(($) => $.settings.sendingProviders.addSender)}
            to={newSenderRoute.to}
            params={params}
          />
        ))
      }
    >
      <DataTable
        refreshQueryKey={listOptions.queryKey}
        data={rows}
        getRowId={(record) => record.id}
        rowClick={onOpen ? { open: onOpen } : 'none'}
        emptyState={
          <EmptyState title={t(($) => $.settings.sendingProviders.account.noSenders)}>
            {canAdd && (
              <EmptyState.Actions>
                {onAdd ? (
                  <Button variant="default" onClick={onAdd}>
                    {t(($) => $.settings.sendingProviders.addSender)}
                  </Button>
                ) : (
                  <ButtonLink variant="default" to={newSenderRoute.to} params={params}>
                    {t(($) => $.settings.sendingProviders.addSender)}
                  </ButtonLink>
                )}
              </EmptyState.Actions>
            )}
          </EmptyState>
        }
        columns={[
          {
            accessorKey: 'name',
            header: t(($) => $.settings.integrations.nameLabel),
            cell: ({ row: { original: record } }) =>
              onOpen ? (
                <RowButton onClick={() => onOpen(record)}>{record.name}</RowButton>
              ) : (
                <AnchorLink
                  to={senderRoute.to}
                  params={{ workspaceId: workspace.id, senderId: record.id }}
                >
                  {record.name}
                </AnchorLink>
              ),
          },
          {
            id: 'sender',
            header: t(($) => $.settings.sendingProviders.sender),
            accessorFn: ({ config }) => {
              if (config.kind === 'connectedSms') {
                return config.settings.from
              }
              if ('from' in config) {
                return config.from
              }
              return config.kind === 'connectedTelegram' ? `@${config.username}` : '-'
            },
          },
          {
            id: 'channel',
            header: t(($) => $.settings.sendingProviders.channel),
            accessorFn: (record) => channelLabels[record.channel],
          },
          {
            accessorKey: 'isDefault',
            header: t(($) => $.settings.integrations.default),
            cell: ({ row: { original: record } }) =>
              record.isDefault ? t(($) => $.settings.integrations.default) : '-',
          },
          {
            id: 'actions',
            header: '',
            meta: { type: 'actions' },
            cell: ({ row: { original: record } }) =>
              canManage ? (
                <RowActionsMenu>
                  {!record.isDefault && (
                    <Menu.Item
                      leftSection={<IconStar size={16} />}
                      onClick={() => makeDefault(record.id)}
                    >
                      {t(($) => $.settings.integrations.makeDefault)}
                    </Menu.Item>
                  )}
                  {record.editableSettings && (
                    <MenuItemLink
                      leftSection={<IconKey size={16} />}
                      to={editSenderRoute.to}
                      params={{ workspaceId: workspace.id, senderId: record.id }}
                    >
                      {t(($) => $.settings.integrations.credentials.editSender)}
                    </MenuItemLink>
                  )}
                  <Menu.Item
                    leftSection={<IconAdjustments size={16} />}
                    onClick={() => setLimits(record)}
                  >
                    {t(($) => $.settings.integrations.providerLimit.edit)}
                  </Menu.Item>
                  <Menu.Item
                    leftSection={<IconTrash size={16} />}
                    onClick={() => deleteIntegration(record.id, record.name)}
                  >
                    {t(($) => $.actions.delete)}
                  </Menu.Item>
                </RowActionsMenu>
              ) : null,
          },
        ]}
      />
      <ProviderLimitModal
        workspaceId={workspace.id}
        integration={canManage ? limits : null}
        onClose={() => setLimits(null)}
      />
    </SendingAccountSection>
  )
}

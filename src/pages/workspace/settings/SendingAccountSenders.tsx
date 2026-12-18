import { Alert, Button, EmptyState, Menu, Stack } from '@mantine/core'
import { IconAdjustments, IconKey, IconStar, IconTrash } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../../components/DataTable.tsx'
import { AddButton } from '../../../components/PageHeader.tsx'
import { RowActionsMenu } from '../../../components/RowActionsMenu.tsx'
import { CreateIntegrationForm } from '../../../components/sending-setup/CreateIntegrationForm.tsx'
import { sendingProviderTile } from '../../../components/sending-setup/providerSetup.ts'
import { siteIntegrationsListOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import type {
  IntegrationChannel,
  SiteIntegrationResource,
} from '../../../generated/site/types.gen.ts'
import { CredentialsModal } from '../CredentialsModal.tsx'
import { ProviderLimitModal } from '../ProviderLimitModal.tsx'
import { useSenderActions } from '../useSenderActions.ts'
import { accountSenders, hasDefaultSender } from './accountSenders.ts'
import { SendingAccountSection } from './SendingAccountSection.tsx'
import type { SendingAccountSectionProps } from './SendingAccountSection.tsx'

// The account's senders with their Channel and default, and the form that adds one on this
// account. Editing a sender's credentials and limits opens the dialogs of the list of Sending
// providers.
export function SendingAccountSenders({
  workspace,
  connection,
  provider,
  canManage,
}: SendingAccountSectionProps) {
  const { t } = useTranslation()
  const listOptions = siteIntegrationsListOptions({ path: { workspaceId: workspace.id } })
  const { data: all } = useSuspenseQuery(listOptions)
  const rows = accountSenders(all, connection.id)
  const [adding, setAdding] = useState(false)
  const [unconfirmed, setUnconfirmed] = useState(false)
  const [credentials, setCredentials] = useState<SiteIntegrationResource>()
  const [limits, setLimits] = useState<SiteIntegrationResource | null>(null)
  const { makeDefault, deleteIntegration } = useSenderActions(workspace.id)
  const tile = provider && sendingProviderTile(provider)
  const channelLabels: Record<IntegrationChannel, string> = {
    email: t(($) => $.settings.integrations.channels.email),
    sms: t(($) => $.settings.integrations.channels.sms),
    telegram: t(($) => $.settings.integrations.channels.telegram),
  }
  const canAdd = canManage && tile !== undefined && !connection.paused
  return (
    <SendingAccountSection
      title={t(($) => $.settings.sendingProviders.account.sendersHeading)}
      actions={
        canAdd &&
        !adding &&
        rows.length > 0 && (
          <AddButton
            label={t(($) => $.settings.sendingProviders.addSender)}
            onClick={() => setAdding(true)}
          />
        )
      }
    >
      {unconfirmed && (
        <Alert role="alert" color="yellow">
          {t(($) => $.settings.sendingProviders.account.saveUnconfirmed)}
        </Alert>
      )}
      <DataTable
        refreshQueryKey={listOptions.queryKey}
        data={rows}
        getRowId={(record) => record.id}
        rowClick="none"
        emptyState={
          <EmptyState title={t(($) => $.settings.sendingProviders.account.noSenders)}>
            {canAdd && !adding && (
              <EmptyState.Actions>
                <Button variant="default" onClick={() => setAdding(true)}>
                  {t(($) => $.settings.sendingProviders.addSender)}
                </Button>
              </EmptyState.Actions>
            )}
          </EmptyState>
        }
        columns={[
          {
            accessorKey: 'name',
            header: t(($) => $.settings.integrations.nameLabel),
          },
          {
            id: 'sender',
            header: t(($) => $.settings.sendingProviders.sender),
            accessorFn: ({ config }) => {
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
                  <Menu.Item
                    leftSection={<IconKey size={16} />}
                    onClick={() => setCredentials(record)}
                  >
                    {t(($) => $.settings.integrations.credentials.editSender)}
                  </Menu.Item>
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
      {canAdd && adding && (
        <Stack>
          <CreateIntegrationForm
            workspaceId={workspace.id}
            tile={tile}
            connection={connection}
            hasActive={hasDefaultSender(all, tile)}
            onBack={() => setAdding(false)}
            onDone={() => {
              setUnconfirmed(false)
              setAdding(false)
            }}
            // A reply lost after the save is told here: the list above reads the account's
            // senders again, so the person sees whether it landed.
            onUnconfirmedSave={() => {
              setAdding(false)
              setUnconfirmed(true)
            }}
          />
        </Stack>
      )}
      {credentials && canManage && (
        <CredentialsModal
          workspaceId={workspace.id}
          integration={credentials}
          onClose={() => setCredentials(undefined)}
        />
      )}
      <ProviderLimitModal
        workspaceId={workspace.id}
        integration={canManage ? limits : null}
        onClose={() => setLimits(null)}
      />
    </SendingAccountSection>
  )
}

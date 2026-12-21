import { Badge, EmptyState } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { linkOptions } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../../components/DataTable.tsx'
import { AddButtonLink } from '../../../components/PageHeader.tsx'
import { ButtonLink } from '../../../components/RouterLink.tsx'
import { RowLink } from '../../../components/RowLink.tsx'
import { senderAddress } from '../../../components/sending-setup/providerGroups.ts'
import { senderCapability } from '../../../components/sending-setup/providerSetup.ts'
import type { SiteIntegrationResource } from '../../../generated/site-orval/models.ts'
import { getSiteIntegrationsListSuspenseQueryOptions } from '../../../generated/site-orval/site-integrations/site-integrations.ts'
import { useAuditLogOffered } from '../../../hooks/useAuditLogOffered.ts'
import { Route as senderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/$senderId.tsx'
import { Route as newSenderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/new.tsx'
import { ProviderIssueBadge, ProviderIssuesModal } from '../ProviderIssues.tsx'
import { accountSenders, addableChannels } from './accountSenders.ts'
import { SenderRowActions } from './SenderRowActions.tsx'
import { SendingAccountSection } from './SendingAccountSection.tsx'
import type { SendingAccountSectionProps } from './SendingAccountSection.tsx'
import { capabilityUnavailable } from './useAccountAccess.ts'
import type { AccountAccess } from './useAccountAccess.ts'
import { useChannelLabels } from './useChannelLabels.ts'

// The account's senders with their status, Channel and default. A row opens the sender's modal over
// the account's page; Add sender, in the section's header, opens the one that adds.
export function SendingAccountSenders({
  workspace,
  connection,
  provider,
  canManage,
  access,
}: SendingAccountSectionProps & { access: AccountAccess }) {
  const { t } = useTranslation()
  const channelLabels = useChannelLabels()
  const listOptions = getSiteIntegrationsListSuspenseQueryOptions(workspace.id)
  const { data: all } = useSuspenseQuery(listOptions)
  const rows = accountSenders(all, connection.id)
  const historyOffered = useAuditLogOffered(workspace.id, rows.length > 0)
  const [issuesId, setIssuesId] = useState<string | null>(null)
  const selected = rows.find((record) => record.id === issuesId)
  const providerId = connection.providerId
  const params = { workspaceId: workspace.id, providerId, accountId: connection.id }
  const link = (record: SiteIntegrationResource) =>
    linkOptions({ to: senderRoute.to, params: { ...params, senderId: record.id } })
  const canAdd =
    canManage &&
    !connection.paused &&
    provider !== undefined &&
    (!access.checking || access.report !== undefined) &&
    addableChannels(provider, rows, access.report).length > 0
  return (
    <SendingAccountSection
      title={t(($) => $.settings.sendingProviders.account.sendersHeading)}
      actions={
        canAdd &&
        rows.length > 0 && (
          <AddButtonLink
            label={t(($) => $.settings.sendingProviders.addSender)}
            to={newSenderRoute.to}
            params={params}
          />
        )
      }
    >
      <DataTable
        refreshQueryKey={listOptions.queryKey}
        data={rows}
        getRowId={(record) => record.id}
        rowClick={{ link }}
        emptyState={
          <EmptyState title={t(($) => $.settings.sendingProviders.account.noSenders)}>
            {canAdd && (
              <EmptyState.Actions>
                <ButtonLink variant="default" to={newSenderRoute.to} params={params}>
                  {t(($) => $.settings.sendingProviders.addSender)}
                </ButtonLink>
              </EmptyState.Actions>
            )}
          </EmptyState>
        }
        columns={[
          {
            accessorKey: 'name',
            header: t(($) => $.settings.integrations.nameLabel),
            cell: ({ row: { original: record } }) => (
              <RowLink link={link(record)}>{record.name}</RowLink>
            ),
          },
          {
            id: 'sender',
            header: t(($) => $.settings.sendingProviders.sender),
            accessorFn: (record) => senderAddress(record),
          },
          {
            id: 'channel',
            header: t(($) => $.settings.sendingProviders.channel),
            accessorFn: (record) => channelLabels[record.channel],
          },
          {
            id: 'status',
            header: t(($) => $.settings.sendingProviders.columns.status),
            cell: ({ row: { original: record } }) => (
              <ProviderIssueBadge
                workspaceId={workspace.id}
                record={record}
                onOpen={() => setIssuesId(record.id)}
                fallback={
                  <Badge variant="light" color={record.enabled ? 'green' : 'gray'}>
                    {record.enabled
                      ? t(($) => $.settings.integrations.senderStatus.enabled)
                      : t(($) => $.settings.integrations.senderStatus.disabled)}
                  </Badge>
                }
              />
            ),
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
            cell: ({ row: { original: record } }) => (
              <SenderRowActions
                workspaceId={workspace.id}
                sender={record}
                canManage={canManage}
                historyOffered={historyOffered}
                activationUnavailable={capabilityUnavailable(
                  access.report,
                  senderCapability(record.channel),
                )}
              />
            ),
          },
        ]}
      />
      {selected ? (
        <ProviderIssuesModal
          workspaceId={workspace.id}
          record={selected}
          canManage={canManage}
          onClose={() => setIssuesId(null)}
        />
      ) : null}
    </SendingAccountSection>
  )
}

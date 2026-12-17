import { Badge, Box, Button, EmptyState, Group, Menu, Stack, Text, Title } from '@mantine/core'
import {
  IconAdjustments,
  IconInbox,
  IconKey,
  IconPower,
  IconStar,
  IconTrash,
} from '@tabler/icons-react'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { linkOptions } from '@tanstack/react-router'
import { useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { RowLink } from '../../components/RowLink.tsx'
import { InboundModal } from '../../components/sending-setup/InboundModal.tsx'
import { senderDomain } from '../../components/sending-setup/senderDomain.ts'
import {
  missingSenderFeedback,
  senderSetupOptions,
} from '../../components/sending-setup/senderSetup.ts'
import { SenderSetupModal } from '../../components/sending-setup/SenderSetupModal.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import {
  siteIntegrationsDeleteMutation,
  siteIntegrationsListOptions,
  siteIntegrationsUpdateMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  ConnectionResource,
  IntegrationChannel,
  SiteIntegrationConfig,
  SiteIntegrationResource,
  SiteWorkspaceResource,
} from '../../generated/site/types.gen.ts'
import { useAuditLogOffered } from '../../hooks/useAuditLogOffered.ts'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as sendingProvidersRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { Route as accountRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers_/accounts/$connectionId.tsx'
import { Route as testInboxRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers_/test-inbox.tsx'
import { AUDIT_TARGET_INTEGRATION } from '../../utils/auditFilter.ts'
import { can } from '../../utils/permissions.ts'
import { HistoryMenuItem } from './AuditLogSection.tsx'
import { CredentialsModal } from './CredentialsModal.tsx'
import { ProviderIssueBadge, ProviderIssuesModal } from './ProviderIssues.tsx'
import { ProviderLimitModal } from './ProviderLimitModal.tsx'
import { ProviderLimitStatus } from './ProviderLimitStatus.tsx'

const HAS_CREDENTIALS: Record<SiteIntegrationConfig['kind'], boolean> = {
  smtp: true,
  connectedSmtp: true,
  ses: true,
  sesCompatible: true,
  connectedSes: true,
  connectedSms: true,
  inbox: false,
  telegram: true,
  connectedTelegram: true,
  twilioApiKey: false,
  twilioAuthToken: false,
}

// The Workspace's providers, read by the list and by the inbound settings. A deleted one is not listed.
const integrationsOptions = (workspaceId: string) =>
  siteIntegrationsListOptions({ path: { workspaceId } })

interface SendingAccount {
  connection: ConnectionResource
  providerName: string
  supportsSending: boolean
  actions?: ReactNode
}

// IntegrationsList shows the providers with the warnings about their send limits; the section's
// boundary shows the load and its failure.
function IntegrationsList({
  workspaceId,
  canManage,
  sendingAccounts,
  senderId,
  onMakeDefault,
  onToggleSender,
  onEditLimits,
  onInbound,
  onDelete,
}: {
  workspaceId: string
  canManage: boolean
  sendingAccounts: SendingAccount[]
  senderId?: string | undefined
  onMakeDefault: (record: SiteIntegrationResource) => void
  onToggleSender: (record: SiteIntegrationResource) => void
  onEditLimits: (record: SiteIntegrationResource) => void
  onInbound: (record: SiteIntegrationResource) => void
  onDelete: (record: SiteIntegrationResource) => void
}) {
  const { t } = useTranslation()
  const listOptions = integrationsOptions(workspaceId)
  const { data } = useSuspenseQuery(listOptions)
  const records = senderId ? data.filter((record) => record.id === senderId) : data
  const [editingSender, setEditingSender] = useState<SiteIntegrationResource>()
  const [issuesId, setIssuesId] = useState<string | null>(null)
  const [setup, setSetup] = useState<{ senderId: string; testOnly: boolean }>()
  const selected = records.find((record) => record.id === issuesId)
  // A row opens the form of its credentials, which a manager reaches; the Test inbox has none, so its
  // row opens its page, which anyone reads.
  const credentials = (record: SiteIntegrationResource) => {
    if (record.config.kind === 'inbox') {
      return linkOptions({ to: testInboxRoute.to, params: { workspaceId } })
    }
    return canManage && HAS_CREDENTIALS[record.config.kind]
      ? linkOptions({
          to: sendingProvidersRoute.to,
          params: { workspaceId },
          search: { credentials: record.id },
        })
      : null
  }
  const historyOffered = useAuditLogOffered(workspaceId, records.length > 0)
  const channelLabels: Record<IntegrationChannel, string> = {
    email: t(($) => $.settings.integrations.channels.email),
    sms: t(($) => $.settings.integrations.channels.sms),
    telegram: t(($) => $.settings.integrations.channels.telegram),
  }
  const groups = accountGroups(sendingAccounts, records).filter(
    ({ rows }) => !senderId || rows.length > 0,
  )
  return (
    <>
      {editingSender && canManage && (
        <CredentialsModal
          workspaceId={workspaceId}
          integration={editingSender}
          onClose={() => setEditingSender(undefined)}
        />
      )}
      {groups.map(({ key, account, rows }) => (
        <Stack
          key={key}
          component={account ? 'section' : 'div'}
          aria-label={account?.connection.name}
          gap="xs"
          mb="md"
        >
          {account && (
            <>
              <Title order={2}>
                <AnchorLink
                  to={accountRoute.to}
                  params={{ workspaceId, connectionId: account.connection.id }}
                  inherit
                >
                  {account.connection.name}
                </AnchorLink>
              </Title>
              <Group gap="sm">
                <Text size="sm">{account.providerName}</Text>
                <Text size="sm">{t(($) => $.settings.sendingProviders.authorization)}</Text>
                <AccountAuthorizationStatus
                  refused={rows.some((record) => record.authorizationRefused)}
                  paused={account.connection.paused}
                />
                {account.connection.managed && (
                  <Badge variant="light" color="gray">
                    {t(($) => $.settings.connections.managed)}
                  </Badge>
                )}
                {account.actions}
              </Group>
              {rows.length === 0 && (
                <Text size="sm" c="dimmed">
                  {t(($) => $.settings.connections.unused)}
                </Text>
              )}
            </>
          )}
          {(!account || rows.length > 0) && (
            <DataTable
              refreshQueryKey={listOptions.queryKey}
              data={rows}
              getRowId={(record) => record.id}
              rowClick={{ link: credentials }}
              columns={[
                {
                  accessorKey: 'name',
                  header: t(($) => $.settings.integrations.nameLabel),
                  cell: ({ row: { original: record } }) => (
                    <Stack gap={4} align="flex-start">
                      <RowLink link={credentials(record)}>
                        <span>{record.name}</span>
                      </RowLink>
                      <ProviderIssueBadge
                        record={record}
                        onOpen={() => setIssuesId(record.id)}
                        fallback={
                          <Badge
                            variant="light"
                            color={record.enabled ? 'green' : 'gray'}
                            size="xs"
                          >
                            {record.enabled
                              ? t(($) => $.settings.integrations.senderStatus.enabled)
                              : t(($) => $.settings.integrations.senderStatus.disabled)}
                          </Badge>
                        }
                      />
                      {canManage &&
                        ((record.provider === 'twilio' &&
                          record.config.kind === 'connectedSms' &&
                          !record.config.callbacksSet) ||
                          (record.enabled &&
                            missingSenderFeedback(record) &&
                            record.inboundAdapters.length > 0)) && (
                          <Button
                            size="compact-xs"
                            variant="subtle"
                            onClick={() => onInbound(record)}
                          >
                            {t(($) => $.settings.integrations.feedback.repair)}
                          </Button>
                        )}
                    </Stack>
                  ),
                },
                {
                  id: 'channel',
                  header: t(($) => $.settings.sendingProviders.channel),
                  accessorFn: (record) => channelLabels[record.channel],
                },
                {
                  id: 'provider',
                  header: t(($) => $.settings.sendingProviders.sender),
                  accessorFn: ({ config, provider }) => {
                    switch (config.kind) {
                      case 'smtp':
                      case 'connectedSmtp':
                      case 'ses':
                      case 'sesCompatible':
                      case 'connectedSes':
                      case 'connectedSms':
                      case 'twilioApiKey':
                      case 'twilioAuthToken':
                        return config.from
                      case 'telegram':
                      case 'connectedTelegram':
                        return `@${config.username}`
                      case 'inbox':
                        break
                    }
                    return provider
                  },
                },
                {
                  accessorKey: 'isDefault',
                  header: t(($) => $.settings.integrations.default),
                  cell: ({ row: { original: record } }) =>
                    record.isDefault ? t(($) => $.settings.integrations.default) : '',
                },
                {
                  accessorKey: 'providerLimit',
                  header: t(($) => $.settings.integrations.providerLimit.title),
                  cell: ({ row: { original: record } }) => (
                    <ProviderLimitStatus status={record.providerLimit} />
                  ),
                },
                {
                  id: 'actions',
                  header: '',
                  meta: { type: 'actions' },
                  cell: ({ row: { original: record } }) =>
                    canManage || historyOffered ? (
                      <Group gap="xs" wrap="nowrap">
                        {canManage && account && !account.connection.paused && (
                          <ContinueSenderSetupButton
                            workspaceId={workspaceId}
                            sender={record}
                            onClick={(testOnly) => setSetup({ senderId: record.id, testOnly })}
                          />
                        )}
                        <RowActionsMenu>
                          {historyOffered ? (
                            <HistoryMenuItem
                              workspaceId={workspaceId}
                              targetType={AUDIT_TARGET_INTEGRATION}
                              targetId={record.id}
                            />
                          ) : null}
                          {canManage && !record.isDefault ? (
                            <Menu.Item
                              leftSection={<IconStar size={16} />}
                              onClick={() => onMakeDefault(record)}
                            >
                              {t(($) => $.settings.integrations.makeDefault)}
                            </Menu.Item>
                          ) : null}
                          {canManage ? (
                            <>
                              {HAS_CREDENTIALS[record.config.kind] ? (
                                <Menu.Item
                                  leftSection={<IconKey size={16} />}
                                  onClick={() => setEditingSender(record)}
                                >
                                  {t(($) => $.settings.integrations.credentials.editSender)}
                                </Menu.Item>
                              ) : null}
                              <Menu.Item
                                leftSection={<IconAdjustments size={16} />}
                                onClick={() => onEditLimits(record)}
                              >
                                {t(($) => $.settings.integrations.providerLimit.edit)}
                              </Menu.Item>
                              {record.config.kind === 'connectedSms' ? (
                                <Menu.Item
                                  leftSection={<IconPower size={16} />}
                                  onClick={() => onToggleSender(record)}
                                >
                                  {record.enabled
                                    ? t(($) => $.settings.integrations.senderStatus.disable)
                                    : t(($) => $.settings.integrations.senderStatus.enable)}
                                </Menu.Item>
                              ) : (
                                <Menu.Item
                                  leftSection={<IconInbox size={16} />}
                                  onClick={() => onInbound(record)}
                                >
                                  {t(($) => $.settings.integrations.inbound.open)}
                                </Menu.Item>
                              )}
                              <Menu.Item
                                leftSection={<IconTrash size={16} />}
                                onClick={() => onDelete(record)}
                              >
                                {t(($) => $.actions.delete)}
                              </Menu.Item>
                            </>
                          ) : null}
                        </RowActionsMenu>
                      </Group>
                    ) : null,
                },
              ]}
              emptyState={<EmptyState title={t(($) => $.settings.integrations.empty)} />}
            />
          )}
        </Stack>
      ))}
      {setup && (
        <SenderSetupModal
          workspaceId={workspaceId}
          senderId={setup.senderId}
          testOnly={setup.testOnly}
          onClose={() => setSetup(undefined)}
        />
      )}
      {selected ? (
        <ProviderIssuesModal record={selected} onClose={() => setIssuesId(null)} />
      ) : null}
    </>
  )
}

function AccountAuthorizationStatus({ refused, paused }: { refused: boolean; paused: boolean }) {
  const { t } = useTranslation()
  return (
    <>
      <Badge variant="light" color={refused ? 'red' : 'gray'}>
        {refused
          ? t(($) => $.settings.sendingProviders.authorizationRefused)
          : t(($) => $.settings.sendingProviders.authorizationConfigured)}
      </Badge>
      {paused && (
        <Badge variant="light" color="yellow">
          {t(($) => $.settings.connections.paused)}
        </Badge>
      )}
    </>
  )
}

function ContinueSenderSetupButton({
  workspaceId,
  sender,
  onClick,
}: {
  workspaceId: string
  sender: SiteIntegrationResource
  onClick: (testOnly: boolean) => void
}) {
  const { t } = useTranslation()
  const domain = senderDomain(sender)
  const { data } = useQuery({
    ...senderSetupOptions(workspaceId),
    enabled: domain !== '',
  })
  const readiness = data?.senders.find(({ id }) => id === sender.id)
  if (!readiness || readiness.status === 'unavailable') {
    return null
  }
  const ready = readiness.status === 'ready'
  return (
    <Button size="compact-sm" variant="default" onClick={() => onClick(ready)}>
      {ready
        ? t(($) => $.settings.sendingProviders.emailSetupDetails.testSender)
        : t(($) => $.settings.sendingProviders.continueSetup)}
    </Button>
  )
}

function accountGroups(accounts: SendingAccount[], records: SiteIntegrationResource[]) {
  const groups = accounts.flatMap((account) => {
    const rows = records.filter(
      ({ config }) => 'connectionId' in config && config.connectionId === account.connection.id,
    )
    return account.supportsSending || rows.length > 0
      ? [{ key: account.connection.id, account, rows }]
      : []
  })
  const attached = new Set(groups.flatMap(({ rows }) => rows.map(({ id }) => id)))
  const other = records.filter(({ id }) => !attached.has(id))
  if (other.length > 0 || groups.length === 0) {
    return [...groups, { key: 'other', account: undefined, rows: other }]
  }
  return groups
}

interface IntegrationsSectionProps {
  workspace: SiteWorkspaceResource
  sendingAccounts: SendingAccount[]
  senderId?: string | undefined
  // The Integration whose inbound settings are open: the page holds that choice in its URL, so that
  // a link opens them (the Needs attention page does).
  inbound: { id: string | undefined; onChange: (id: string | undefined) => void }
}

export function IntegrationsSection({
  workspace,
  sendingAccounts,
  senderId,
  inbound: { id: inboundId, onChange: setInboundId },
}: IntegrationsSectionProps) {
  const workspaceId = workspace.id
  const { t } = useTranslation()
  const canManageIntegrations = can(workspace, 'integrations:manage')

  // The list the boundary below loads, read here only to find the provider the URL names.
  const integrationsQuery = useQuery(integrationsOptions(workspaceId))

  const [editing, setEditing] = useState<SiteIntegrationResource | null>(null)
  const inbound = (integrationsQuery.data ?? []).find((r) => r.id === inboundId) ?? null

  // A deleted provider is never restored: the person types its name to confirm.
  const deleteIntegration = useDeleteResource({
    mutation: siteIntegrationsDeleteMutation(),
    workspaceId,
    successMessage: t(($) => $.settings.integrations.deleted),
    errorTitle: t(($) => $.settings.integrations.deleteError),
    consequence: t(($) => $.settings.integrations.deleteConsequence),
  })

  // Promoting a provider clears the channel's current default on the server; the QueryClient then
  // reads the list again.
  const defaultMutation = useResourceMutation({
    mutation: siteIntegrationsUpdateMutation(),
    successMessage: t(($) => $.settings.integrations.defaultChanged),
    errorTitle: t(($) => $.settings.integrations.defaultError),
  })

  const senderMutation = useResourceMutation({
    mutation: siteIntegrationsUpdateMutation(),
    errorTitle: t(($) => $.settings.integrations.senderStatus.updateError),
  })

  return (
    <Box>
      <QueryBoundary
        fallback={<TableSkeleton />}
        errorTitle={t(($) => $.settings.integrations.loadError)}
      >
        <IntegrationsList
          workspaceId={workspaceId}
          sendingAccounts={sendingAccounts}
          senderId={senderId}
          canManage={canManageIntegrations}
          onMakeDefault={(record) =>
            defaultMutation.mutate({
              path: { workspaceId, id: record.id },
              body: { isDefault: true },
            })
          }
          onToggleSender={(record) =>
            senderMutation.mutate({
              path: { workspaceId, id: record.id },
              body: { enabled: !record.enabled },
            })
          }
          onEditLimits={setEditing}
          onInbound={(record) => setInboundId(record.id)}
          onDelete={(record) => deleteIntegration(record.id, record.name)}
        />
      </QueryBoundary>
      <ProviderLimitModal
        workspaceId={workspaceId}
        integration={editing}
        onClose={() => setEditing(null)}
      />
      <InboundModal
        workspaceId={workspaceId}
        integration={canManageIntegrations ? inbound : null}
        onClose={() => setInboundId(undefined)}
      />
    </Box>
  )
}

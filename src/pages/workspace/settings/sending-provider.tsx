import { Badge, Button, EmptyState, Group, Stack, Text, Title } from '@mantine/core'
import { IconInbox } from '@tabler/icons-react'
import { useSuspenseQueries } from '@tanstack/react-query'
import { linkOptions } from '@tanstack/react-router'
import { upperFirst } from 'es-toolkit'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../../components/DataTable.tsx'
import { Icon } from '../../../components/Icon.tsx'
import { NotFoundPage } from '../../../components/NotFoundPage.tsx'
import { AddButton, AddButtonLink } from '../../../components/PageHeader.tsx'
import { ProviderGuide } from '../../../components/ProviderGuide.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { AnchorLink, ButtonLink } from '../../../components/RouterLink.tsx'
import { RowLink } from '../../../components/RowLink.tsx'
import { providerGroups, senderAddress } from '../../../components/sending-setup/providerGroups.ts'
import type {
  ProviderAccount,
  ProviderGroup,
} from '../../../components/sending-setup/providerGroups.ts'
import { SendingProviderLogo } from '../../../components/sending-setup/ProviderHeader.tsx'
import { senderUseSchema } from '../../../components/sending-setup/providerSetup.ts'
import { useChannelLabels } from '../../../components/sending-setup/useChannelLabels.ts'
import { TableSkeleton } from '../../../components/Skeletons.tsx'
import { StatusIndicator } from '../../../components/StatusIndicator.tsx'
import { schemaDefaults } from '../../../forms/schemaForm.ts'
import { IntegrationChannel as zIntegrationChannel } from '../../../generated/site-orval/forms.ts'
import type {
  SiteIntegrationResource,
  SiteProviderCatalogEntry,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsCatalogSuspenseQueryOptions,
  getSiteConnectionsListSuspenseQueryOptions,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import {
  getSiteIntegrationsListSuspenseQueryOptions,
  useSiteIntegrationsCreate,
} from '../../../generated/site-orval/site-integrations/site-integrations.ts'
import { useAuditLogOffered } from '../../../hooks/useAuditLogOffered.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { Route as capturedMessagesRoute } from '../../../routes/workspaces/$workspaceId/captured-messages/index.tsx'
import { Route as sendingProvidersRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId.tsx'
import { Route as accountRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId.tsx'
import { Route as newAccountRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/new.tsx'
import { catalogEntry } from '../../../utils/catalogEntry.ts'
import { can } from '../../../utils/permissions.ts'
import { ConnectionActions } from './ConnectionActions.tsx'
import { SenderRowActions } from './SenderRowActions.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

// A Provider's page: its accounts under its heading, by the Provider's own word for one, or, for a
// Built-in provider that has none, its senders (ADR 0319).
export function SendingProviderPage() {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<TableSkeleton />}
      errorTitle={t(($) => $.settings.providerCatalog.loadError)}
    >
      <ProviderPage />
    </QueryBoundary>
  )
}

function ProviderPage() {
  const { t } = useTranslation()
  const { workspaceId, providerId } = Route.useParams()

  const [{ data: catalog }, { data: connections }, { data: senders }] = useSuspenseQueries({
    queries: [
      getSiteConnectionsCatalogSuspenseQueryOptions(workspaceId),
      getSiteConnectionsListSuspenseQueryOptions(workspaceId),
      getSiteIntegrationsListSuspenseQueryOptions(workspaceId),
    ],
  })
  const provider = catalogEntry(catalog, providerId)
  if (!provider) {
    return <NotFoundPage />
  }
  const group = providerGroups(connections, catalog, senders).find(
    (candidate) => candidate.providerId === providerId,
  ) ?? {
    providerId,
    provider,
    name: provider.displayName,
    builtIn: provider.builtIn,
    accounts: [],
    senders: [],
    channels: [],
    paused: 0,
    attention: 0,
  }
  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={provider.displayName}
      trail={
        <AnchorLink to={sendingProvidersRoute.to} params={{ workspaceId }}>
          {t(($) => $.settings.sendingProviders.title)}
        </AnchorLink>
      }
      logo={<SendingProviderLogo provider={provider} workspaceId={workspaceId} />}
      renderAdd={(workspace) =>
        can(workspace, 'integrations:manage') &&
        (provider.builtIn ? (
          <AddSender workspaceId={workspaceId} provider={provider} />
        ) : (
          <AddAccount workspaceId={workspaceId} provider={provider} />
        ))
      }
    >
      {(workspace) => (
        <Stack gap="xl">
          {provider.builtIn ? (
            <BuiltInSenders
              workspaceId={workspaceId}
              provider={provider}
              senders={group.senders}
              canManage={can(workspace, 'integrations:manage')}
            />
          ) : (
            <AccountsTable
              workspaceId={workspaceId}
              group={group}
              provider={provider}
              canManage={can(workspace, 'integrations:manage')}
            />
          )}
          <HowToConnect provider={provider} />
        </Stack>
      )}
    </SettingsFrame>
  )
}

function AddAccount({
  workspaceId,
  provider,
}: {
  workspaceId: string
  provider: SiteProviderCatalogEntry
}) {
  const { t } = useTranslation()
  return (
    <AddButtonLink
      to={newAccountRoute.to}
      resetScroll
      params={{ workspaceId, providerId: provider.providerId }}
      label={t(($) => $.settings.sendingProviders.addNoun, { noun: provider.accountNoun })}
    />
  )
}

// A Built-in provider has no account to connect: its sender is made from its use schema's
// defaults, which is all it asks for (ADR 0319).
function AddSender({
  workspaceId,
  provider,
}: {
  workspaceId: string
  provider: SiteProviderCatalogEntry
}) {
  const { t } = useTranslation()
  const create = useAddBuiltInSender(workspaceId, provider)
  return <AddButton label={t(($) => $.settings.sendingProviders.addSender)} onClick={create.add} />
}

function useAddBuiltInSender(workspaceId: string, provider: SiteProviderCatalogEntry) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const mutation = useSiteIntegrationsCreate({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.settings.integrations.saved)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.integrations.createError),
        ),
    },
  })
  const channel = zIntegrationChannel.options.find(
    (candidate) => senderUseSchema(provider, candidate) !== '',
  )
  return {
    pending: mutation.isPending,
    add: () => {
      if (!channel) {
        return
      }
      mutation.mutate({
        workspaceId,
        data: {
          config: {
            kind: 'generic',
            providerId: provider.providerId,
            channel,
            values: schemaDefaults(senderUseSchema(provider, channel)),
          },
        },
      })
    },
  }
}

function AccountsTable({
  workspaceId,
  group,
  provider,
  canManage,
}: {
  workspaceId: string
  group: ProviderGroup
  provider: SiteProviderCatalogEntry
  canManage: boolean
}) {
  const { t } = useTranslation()
  const channelLabels = useChannelLabels()

  const single = provider.sendersPerAccount === 'one'
  const link = ({ connection }: ProviderAccount) =>
    linkOptions({
      to: accountRoute.to,
      params: { workspaceId, providerId: provider.providerId, accountId: connection.id },
    })
  return (
    <DataTable
      data={group.accounts}
      getRowId={({ connection }) => connection.id}
      rowClick={{ link }}
      refreshQueryKey={getSiteConnectionsListSuspenseQueryOptions(workspaceId).queryKey}
      refreshAlsoQueryKeys={[getSiteIntegrationsListSuspenseQueryOptions(workspaceId).queryKey]}
      emptyState={
        <EmptyState
          title={t(($) => $.settings.sendingProviders.noNouns, {
            nouns: provider.accountNounPlural,
          })}
        >
          {canManage && (
            <EmptyState.Actions>
              <ButtonLink
                variant="default"
                to={newAccountRoute.to}
                params={{ workspaceId, providerId: provider.providerId }}
              >
                {t(($) => $.settings.sendingProviders.addNoun, { noun: provider.accountNoun })}
              </ButtonLink>
            </EmptyState.Actions>
          )}
        </EmptyState>
      }
      columns={[
        {
          id: 'name',
          header: upperFirst(provider.accountNoun),
          accessorFn: ({ connection }) => connection.name,
          cell: ({ row: { original: account } }) => (
            <Group gap="xs" wrap="nowrap">
              <RowLink link={link(account)}>{account.connection.name}</RowLink>
              {account.connection.managed && (
                <Badge variant="light" color="gray" size="xs">
                  {t(($) => $.settings.connections.managed)}
                </Badge>
              )}
            </Group>
          ),
        },
        {
          id: 'senders',
          header: single
            ? t(($) => $.settings.sendingProviders.sender)
            : t(($) => $.settings.sendingProviders.senders),
          accessorFn: ({ senders }) => senders.map((sender) => senderAddress(sender)).join(' '),
          cell: ({ row: { original: account } }) =>
            account.senders.length === 0 ? (
              <Text size="sm" c="dimmed">
                {t(($) => $.settings.sendingProviders.noSenders)}
              </Text>
            ) : (
              <Stack gap={0}>
                {account.senders.map((sender) => (
                  <Group gap="xs" key={sender.id}>
                    <Text size="sm">{senderAddress(sender)}</Text>
                    {!single && (
                      <Text size="xs" c="dimmed">
                        {channelLabels[sender.channel]}
                      </Text>
                    )}
                    {/* A held account says so once, in its status (ADR 0327). */}
                    {sender.needsAttention && sender.connectionHold === null && (
                      <StatusIndicator type="warning">
                        {t(($) => $.settings.sendingProviders.status.needsAttention)}
                      </StatusIndicator>
                    )}
                  </Group>
                ))}
              </Stack>
            ),
        },
        {
          id: 'status',
          header: t(($) => $.settings.sendingProviders.columns.status),
          cell: ({ row: { original: account } }) => <AccountStatus account={account} />,
        },
        {
          id: 'actions',
          header: t(($) => $.table.actions),
          meta: { type: 'actions' },
          cell: ({ row: { original: account } }) => (
            <ConnectionActions
              workspaceId={workspaceId}
              connection={account.connection}
              canManage={canManage}
            />
          ),
        },
      ]}
    />
  )
}

// The account's one status: what needs the Member first wins (docs/standards/ui.md, "Status and
// its details"): the hold of its provider, then paused, then what the server flags on the account. A
// sender that needs a look says so beside its own address.
function AccountStatus({ account }: { account: ProviderAccount }) {
  const { t } = useTranslation()
  const { hold } = account.connection.standing
  // A Connection holds its senders for two causes only (ADR 0327): the provider stopped the account
  // or refused its credentials; the status names which.
  if (hold !== null) {
    return (
      <StatusIndicator type="error">
        {hold === 'provider_stopped'
          ? t(($) => $.settings.sendingProviders.account.accessStopped)
          : t(($) => $.settings.sendingProviders.account.accessRefused)}
      </StatusIndicator>
    )
  }
  if (account.connection.paused) {
    return (
      <StatusIndicator type="stopped">{t(($) => $.settings.connections.paused)}</StatusIndicator>
    )
  }
  if (account.connection.needsAttention) {
    return (
      <StatusIndicator type="warning">
        {t(($) => $.settings.sendingProviders.status.needsAttention)}
      </StatusIndicator>
    )
  }
  return (
    <StatusIndicator type="success">
      {t(($) => $.settings.sendingProviders.status.ok)}
    </StatusIndicator>
  )
}

function BuiltInSenders({
  workspaceId,
  provider,
  senders,
  canManage,
}: {
  workspaceId: string
  provider: SiteProviderCatalogEntry
  senders: SiteIntegrationResource[]
  canManage: boolean
}) {
  const { t } = useTranslation()
  const channelLabels = useChannelLabels()
  const create = useAddBuiltInSender(workspaceId, provider)

  const historyOffered = useAuditLogOffered(workspaceId, senders.length > 0)
  return (
    <Stack gap="xs">
      <Group>
        <ButtonLink
          variant="default"
          leftSection={<Icon icon={IconInbox} />}
          to={capturedMessagesRoute.to}
          params={{ workspaceId }}
        >
          {t(($) => $.nav.capturedMessages)}
        </ButtonLink>
      </Group>
      <DataTable
        data={senders}
        getRowId={(sender) => sender.id}
        rowClick="none"
        refreshQueryKey={getSiteIntegrationsListSuspenseQueryOptions(workspaceId).queryKey}
        emptyState={
          <EmptyState title={t(($) => $.settings.sendingProviders.noSenders)}>
            {canManage && (
              <EmptyState.Actions>
                <Button variant="default" loading={create.pending} onClick={create.add}>
                  {t(($) => $.settings.sendingProviders.addSender)}
                </Button>
              </EmptyState.Actions>
            )}
          </EmptyState>
        }
        columns={[
          {
            id: 'name',
            header: t(($) => $.settings.integrations.nameLabel),
            accessorFn: (sender) => sender.name,
          },
          {
            id: 'channel',
            header: t(($) => $.settings.sendingProviders.channel),
            accessorFn: (sender) => channelLabels[sender.channel],
          },
          {
            id: 'default',
            header: t(($) => $.settings.integrations.default),
            accessorFn: (sender) =>
              sender.isDefault ? t(($) => $.settings.integrations.default) : '',
          },
          {
            id: 'actions',
            header: '',
            meta: { type: 'actions' },
            cell: ({ row: { original: sender } }) => (
              <SenderRowActions
                workspaceId={workspaceId}
                sender={sender}
                canManage={canManage}
                historyOffered={historyOffered}
              />
            ),
          },
        ]}
      />
    </Stack>
  )
}

function HowToConnect({ provider }: { provider: SiteProviderCatalogEntry }) {
  const { t } = useTranslation()
  return (
    <Stack gap="xs">
      <Title order={2}>
        {t(($) => $.settings.sendingProviders.howToConnect, { provider: provider.displayName })}
      </Title>
      {provider.description && <Text variant="description">{provider.description}</Text>}
      <ProviderGuide entry={provider} order={3} />
    </Stack>
  )
}

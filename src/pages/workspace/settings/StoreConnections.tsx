import { Alert, Badge, EmptyState, Menu, Modal, Stack } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconPencil } from '@tabler/icons-react'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../../components/DataTable.tsx'
import { AddButton } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { RowActionsMenu } from '../../../components/RowActionsMenu.tsx'
import { RowButton } from '../../../components/RowLink.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { ProviderCapability, ProviderSetup } from '../../../generated/site-orval/models.ts'
import type {
  ConnectionResource,
  SiteProviderCatalogEntry,
  SiteWorkspaceResource,
} from '../../../generated/site-orval/models.ts'
import { getSiteConnectionsListSuspenseQueryOptions } from '../../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteDataSourcesListSuspenseQueryOptions } from '../../../generated/site-orval/site-data-sources/site-data-sources.ts'
import { readStoreOAuth, rememberStoreOAuth } from '../../../utils/storeOAuth.ts'
import { OAuthConnectionForm } from './OAuthConnectionForm.tsx'
import { ProviderSetupNotice } from './ProviderSetupNotice.tsx'
import { StoreConnectionDetails } from './StoreConnectionDetails.tsx'
import { StoreOrderStatus } from './StoreOrderStatus.tsx'

function AddStoreConnection({
  workspaceId,
  provider,
  label,
}: {
  workspaceId: string
  provider: SiteProviderCatalogEntry
  label: string
}) {
  const [opened, { open, close }] = useDisclosure()
  if (provider.setup !== ProviderSetup.oauth || !provider.canAuthorizeAccount) {
    return null
  }
  const providerId = provider.providerId
  const attempt = opened ? readStoreOAuth(workspaceId) : undefined
  return (
    <>
      <AddButton label={label} onClick={open} />
      <Modal opened={opened} onClose={close} title={label}>
        <OAuthConnectionForm
          key={providerId}
          onCancel={close}
          workspaceId={workspaceId}
          providerId={providerId}
          accountSchema={provider.accountSchema}
          draft={attempt?.providerId === providerId ? attempt.draft : undefined}
          onRedirect={(url, draft) => rememberStoreOAuth(workspaceId, url, { providerId, draft })}
        />
      </Modal>
    </>
  )
}

interface StoreConnectionsProps {
  workspace: SiteWorkspaceResource
  provider: SiteProviderCatalogEntry
  addLabel: string
  connectionId?: string | undefined
  onSelect: (connectionId?: string) => void
}

export function StoreConnections(props: StoreConnectionsProps) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.settings.connections.loadError)}
    >
      <StoreConnectionTable {...props} />
    </QueryBoundary>
  )
}

function StoreConnectionTable({
  workspace,
  provider,
  addLabel,
  connectionId,
  onSelect,
}: StoreConnectionsProps) {
  const { t } = useTranslation()
  const path = { workspaceId: workspace.id }
  const options = getSiteConnectionsListSuspenseQueryOptions(path.workspaceId)
  const activityOptions = getSiteDataSourcesListSuspenseQueryOptions(path.workspaceId)
  const [{ data }, { data: summaries }] = useSuspenseQueries({
    queries: [options, activityOptions],
  })
  const activity = new Map(
    summaries
      .find(({ providerId }) => providerId === provider.providerId)
      ?.storeActivity.map(({ connectionId: id, lastActivityAt }) => [id, lastActivityAt]),
  )
  const stores = data.filter(({ providerId }) => providerId === provider.providerId)
  const selected = stores.find(({ id }) => id === connectionId)
  const tracksOrders = provider.capabilities.includes(ProviderCapability.businessEvents)
  const openStore = (store: ConnectionResource) => onSelect(store.id)
  const close = () => onSelect()
  const addButton = provider.canAuthorizeAccount && (
    <AddStoreConnection workspaceId={workspace.id} provider={provider} label={addLabel} />
  )

  return (
    <Stack>
      <DataTable
        striped
        attributes={{ table: { 'aria-label': t(($) => $.settings.store.connections) } }}
        data={stores}
        getRowId={(store) => store.id}
        rowClick={{ open: openStore }}
        search={false}
        refreshQueryKey={options.queryKey}
        refreshAlsoQueryKeys={[activityOptions.queryKey]}
        tableActions={stores.length > 0 && addButton}
        emptyState={
          <EmptyState title={t(($) => $.settings.eventSources.noConnections)}>
            {addButton && <EmptyState.Actions>{addButton}</EmptyState.Actions>}
          </EmptyState>
        }
        columns={[
          {
            accessorKey: 'name',
            header: t(($) => $.settings.connections.name),
            cell: ({ row: { original: store } }) => (
              <RowButton onClick={() => openStore(store)}>{store.name}</RowButton>
            ),
          },
          {
            id: 'activity',
            header: t(($) => $.settings.dataSources.lastActivity),
            cell: ({ row }) => {
              const latest = activity.get(row.original.id)
              return latest ? (
                <RelativeTime value={latest} />
              ) : (
                t(($) => $.settings.dataSources.waitingForActivity)
              )
            },
          },
          {
            id: 'status',
            header: t(($) => $.settings.dataSources.columns.status),
            cell: ({ row: { original: store } }) => {
              if (store.paused) {
                return (
                  <Badge variant="light" color="gray">
                    {t(($) => $.settings.dataSources.storePaused)}
                  </Badge>
                )
              }
              return tracksOrders ? <StoreOrderStatus state={store.orderSubscriptionState} /> : '-'
            },
          },
          {
            id: 'actions',
            header: t(($) => $.table.actions),
            meta: { type: 'actions' },
            cell: ({ row: { original: store } }) => (
              <RowActionsMenu>
                <Menu.Item leftSection={<IconPencil size={16} />} onClick={() => openStore(store)}>
                  {t(($) => $.settings.eventSources.connectionSettings)}
                </Menu.Item>
              </RowActionsMenu>
            ),
          },
        ]}
      />
      {!provider.canAuthorizeAccount && <ProviderSetupNotice entry={provider} />}
      <Modal
        opened={connectionId !== undefined}
        size="xl"
        title={selected?.name ?? t(($) => $.settings.eventSources.connectionSettings)}
        onClose={close}
      >
        {selected ? (
          <StoreConnectionDetails
            key={selected.id}
            workspace={workspace}
            provider={provider}
            connectionId={selected.id}
            onDelete={close}
          />
        ) : (
          <Alert>{t(($) => $.settings.store.connectionNotFound)}</Alert>
        )}
      </Modal>
    </Stack>
  )
}

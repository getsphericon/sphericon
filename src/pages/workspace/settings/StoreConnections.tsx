import { Alert, EmptyState, Menu, Stack } from '@mantine/core'
import { IconPencil } from '@tabler/icons-react'
import { useSuspenseQueries, useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../../components/DataTable.tsx'
import { FormModal } from '../../../components/FormModal.tsx'
import { Icon } from '../../../components/Icon.tsx'
import { AddButtonLink } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { RoutedDialog } from '../../../components/RoutedDialog.tsx'
import { ButtonLink } from '../../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../../components/RowActionsMenu.tsx'
import { RowButton } from '../../../components/RowLink.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { StatusIndicator } from '../../../components/StatusIndicator.tsx'
import { ProviderSetup } from '../../../generated/site-orval/models.ts'
import type {
  ConnectionResource,
  SiteProviderCatalogEntry,
  SiteWorkspaceResource,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsCatalogSuspenseQueryOptions,
  getSiteConnectionsListSuspenseQueryOptions,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteDataSourcesListSuspenseQueryOptions } from '../../../generated/site-orval/site-data-sources/site-data-sources.ts'
import { Route as platformRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform.tsx'
import { Route as newRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform/connections/new.tsx'
import { dataSourceEntry } from '../../../utils/catalogEntry.ts'
import { can } from '../../../utils/permissions.ts'
import { readStoreOAuth, rememberStoreOAuth } from '../../../utils/storeOAuth.ts'
import { workspaceOptions } from '../../../utils/workspace.ts'
import { DataSourceConnectionForm } from './DataSourceConnectionForm.tsx'
import { OAuthConnectionForm } from './OAuthConnectionForm.tsx'
import { ProviderSetupNotice } from './ProviderSetupNotice.tsx'
import { StoreConnectionDetails } from './StoreConnectionDetails.tsx'

// The dialog of a new store connection over its platform's page, at an address of its own
// (ADR 0348). A return from the store's OAuth page lands on the platform, and the next opening
// starts from the draft kept in this tab.
export function NewStoreConnectionModal() {
  const { t } = useTranslation()
  const { workspaceId, platform } = newRoute.useParams()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  return (
    <RoutedDialog
      list={platformRoute.to}
      title={t(($) => $.settings.store.addConnection)}
      allowed={can(workspace, 'integrations:manage')}
    >
      {(close) => (
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.settings.providerCatalog.loadError)}
        >
          <NewStoreConnection
            workspaceId={workspaceId}
            platform={platform}
            onCancel={() => close()}
          />
        </QueryBoundary>
      )}
    </RoutedDialog>
  )
}

// The setup the platform's Provider offers, or why it offers none.
function NewStoreConnection({
  workspaceId,
  platform,
  onCancel,
}: {
  workspaceId: string
  platform: string
  onCancel: () => void
}) {
  const { t } = useTranslation()
  const navigate = newRoute.useNavigate()
  const { data: catalog } = useSuspenseQuery(
    getSiteConnectionsCatalogSuspenseQueryOptions(workspaceId),
  )
  const provider = dataSourceEntry(catalog, platform)
  const attempt = readStoreOAuth(workspaceId)

  if (!provider?.canAuthorizeAccount && !provider?.canCreateConnection) {
    // Neither kind of setup has a notice of its own: it says nothing about a store.
    return provider?.setup === 'eventSource' || provider?.setup === 'guideOnly' ? (
      <Alert>{t(($) => $.settings.store.setupUnavailable)}</Alert>
    ) : (
      <ProviderSetupNotice entry={provider} />
    )
  }
  if (provider.setup === ProviderSetup.oauth) {
    return (
      <OAuthConnectionForm
        key={platform}
        onCancel={onCancel}
        workspaceId={workspaceId}
        providerId={platform}
        accountSchema={provider.accountSchema}
        draft={attempt?.providerId === platform ? attempt.draft : undefined}
        onRedirect={(url, draft) =>
          rememberStoreOAuth(workspaceId, url, { providerId: platform, draft })
        }
      />
    )
  }
  return (
    <DataSourceConnectionForm
      key={platform}
      workspaceId={workspaceId}
      provider={provider}
      onCancel={onCancel}
      onSaved={(id) =>
        void navigate({
          to: platformRoute.to,
          params: { workspaceId, platform },
          search: { connectionId: id, page: 1 },
          replace: true,
          resetScroll: false,
          ignoreBlocker: true,
        })
      }
    />
  )
}

interface StoreConnectionsProps {
  workspace: SiteWorkspaceResource
  provider: SiteProviderCatalogEntry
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
  connectionId,
  onSelect,
}: StoreConnectionsProps) {
  const { t } = useTranslation()
  const options = getSiteConnectionsListSuspenseQueryOptions(workspace.id)
  const activityOptions = getSiteDataSourcesListSuspenseQueryOptions(workspace.id)
  const [{ data }, { data: summaries }] = useSuspenseQueries({
    queries: [options, activityOptions],
  })
  const activity = new Map(
    summaries
      .find(({ providerId }) => providerId === provider.providerId)
      ?.connectionActivity.map(({ connectionId: id, lastActivityAt }) => [id, lastActivityAt]),
  )
  const stores = data.filter(({ providerId }) => providerId === provider.providerId)
  const selected = stores.find(({ id }) => id === connectionId)
  const openStore = (store: ConnectionResource) => onSelect(store.id)
  const close = () => onSelect()
  const canAdd = provider.canAuthorizeAccount || provider.canCreateConnection
  const addLabel = t(($) => $.settings.store.addConnection)
  const addLink = {
    to: newRoute.to,
    params: { workspaceId: workspace.id, platform: provider.providerId },
    search: true,
    resetScroll: false,
  } as const

  return (
    <Stack>
      <DataTable
        attributes={{ table: { 'aria-label': t(($) => $.settings.store.connections) } }}
        data={stores}
        getRowId={(store) => store.id}
        rowClick={{ open: openStore }}
        search={false}
        refreshQueryKey={options.queryKey}
        refreshAlsoQueryKeys={[activityOptions.queryKey]}
        tableActions={
          stores.length > 0 &&
          canAdd && <AddButtonLink variant="default" label={addLabel} {...addLink} />
        }
        emptyState={
          <EmptyState title={t(($) => $.settings.eventSources.noConnections)}>
            {canAdd && (
              <EmptyState.Actions>
                <ButtonLink variant="default" {...addLink}>
                  {addLabel}
                </ButtonLink>
              </EmptyState.Actions>
            )}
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
                  <StatusIndicator type="stopped">
                    {t(($) => $.settings.dataSources.storePaused)}
                  </StatusIndicator>
                )
              }
              return '-'
            },
          },
          {
            id: 'actions',
            header: t(($) => $.table.actions),
            meta: { type: 'actions' },
            cell: ({ row: { original: store } }) => (
              <RowActionsMenu>
                <Menu.Item
                  leftSection={<Icon icon={IconPencil} />}
                  onClick={() => openStore(store)}
                >
                  {t(($) => $.settings.eventSources.connectionSettings)}
                </Menu.Item>
              </RowActionsMenu>
            ),
          },
        ]}
      />
      {!canAdd && <ProviderSetupNotice entry={provider} />}
      <FormModal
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
      </FormModal>
    </Stack>
  )
}

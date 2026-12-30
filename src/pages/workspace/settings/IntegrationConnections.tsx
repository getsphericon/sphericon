import { EmptyState, Stack } from '@mantine/core'
import { IconPencil } from '@tabler/icons-react'
import { useSuspenseQueries, useSuspenseQuery } from '@tanstack/react-query'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../../components/DataTable.tsx'
import { Icon } from '../../../components/Icon.tsx'
import { AddButtonLink } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { RoutedDialog } from '../../../components/RoutedDialog.tsx'
import { ButtonLink, MenuItemLink } from '../../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../../components/RowActionsMenu.tsx'
import { RowLink } from '../../../components/RowLink.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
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
import { Route as platformRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations_/$providerId.tsx'
import { Route as newRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations_/$providerId/connections/new.tsx'
import { integrationEntry } from '../../../utils/catalogEntry.ts'
import { integrationConnectionLink } from '../../../utils/dataSourceLink.ts'
import { can } from '../../../utils/permissions.ts'
import { workspaceOptions } from '../../../utils/workspace.ts'
import { ConnectionStatusIndicator } from './connection/ConnectionStatusIndicator.tsx'
import { NewAccountConnection } from './connection/NewAccountConnection.tsx'
import { ProviderSetupNotice } from './ProviderSetupNotice.tsx'

// The dialog of a new Connection over the page of its service, at an address of its own (ADR 0348). A
// return from the Provider's OAuth page lands on the service, and the next opening starts from the
// draft kept in this tab.
export function NewConnectionModal() {
  const { t } = useTranslation()
  const { workspaceId, providerId } = newRoute.useParams()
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
          <NewConnection
            workspaceId={workspaceId}
            providerId={providerId}
            onCancel={() => close()}
          />
        </QueryBoundary>
      )}
    </RoutedDialog>
  )
}

// The setup the Provider offers, or why it offers none.
function NewConnection({
  workspaceId,
  providerId,
  onCancel,
}: {
  workspaceId: string
  providerId: string
  onCancel: () => void
}) {
  const navigate = newRoute.useNavigate()
  const { data: catalog } = useSuspenseQuery(
    getSiteConnectionsCatalogSuspenseQueryOptions(workspaceId),
  )
  const provider = integrationEntry(catalog, providerId)

  if (!provider?.canAuthorizeAccount && !provider?.canCreateConnection) {
    return <ProviderSetupNotice entry={provider} task="connection" />
  }
  return (
    <NewAccountConnection
      workspaceId={workspaceId}
      provider={provider}
      onCancel={onCancel}
      onSaved={(id) =>
        void navigate({
          ...integrationConnectionLink(workspaceId, providerId, id),
          replace: true,
          ignoreBlocker: true,
        })
      }
    />
  )
}

interface IntegrationConnectionsProps {
  workspace: SiteWorkspaceResource
  providerId: string
  // Undefined for a Provider the catalog does not list.
  provider: SiteProviderCatalogEntry | undefined
}

// The accounts of a service, each a Connection with a page of its own.
export function IntegrationConnections(props: IntegrationConnectionsProps) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.settings.connections.loadError)}
    >
      <ConnectionTable {...props} />
    </QueryBoundary>
  )
}

function ConnectionTable({ workspace, providerId, provider }: IntegrationConnectionsProps) {
  const { t } = useTranslation()
  const options = getSiteConnectionsListSuspenseQueryOptions(workspace.id)
  const activityOptions = getSiteDataSourcesListSuspenseQueryOptions(workspace.id)
  const [{ data }, { data: summaries }] = useSuspenseQueries({
    queries: [options, activityOptions],
  })
  const activity = new Map(
    summaries
      .find((summary) => summary.providerId === providerId)
      ?.connectionActivity.map(({ connectionId: id, lastActivityAt }) => [id, lastActivityAt]),
  )
  const connections = data.filter((connection) => connection.providerId === providerId)
  const link = ({ id }: ConnectionResource) =>
    linkOptions(integrationConnectionLink(workspace.id, providerId, id))
  const canAdd = provider?.canAuthorizeAccount || provider?.canCreateConnection
  const addLabel = t(($) => $.settings.store.addConnection)
  const addLink = {
    to: newRoute.to,
    params: { workspaceId: workspace.id, providerId },
    search: true,
    resetScroll: false,
  } as const

  return (
    <Stack>
      <DataTable
        attributes={{ table: { 'aria-label': t(($) => $.settings.store.connections) } }}
        data={connections}
        getRowId={({ id }) => id}
        rowClick={{ link }}
        search={false}
        refreshQueryKey={options.queryKey}
        refreshAlsoQueryKeys={[activityOptions.queryKey]}
        tableActions={
          connections.length > 0 &&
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
            cell: ({ row: { original } }) => (
              <RowLink link={link(original)}>{original.name}</RowLink>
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
            cell: ({ row: { original } }) => <ConnectionStatusIndicator connection={original} />,
          },
          {
            id: 'actions',
            header: t(($) => $.table.actions),
            meta: { type: 'actions' },
            cell: ({ row: { original } }) => (
              <RowActionsMenu>
                <MenuItemLink leftSection={<Icon icon={IconPencil} />} {...link(original)}>
                  {t(($) => $.settings.eventSources.connectionSettings)}
                </MenuItemLink>
              </RowActionsMenu>
            ),
          },
        ]}
      />
      {!canAdd && <ProviderSetupNotice entry={provider} task="connection" />}
    </Stack>
  )
}

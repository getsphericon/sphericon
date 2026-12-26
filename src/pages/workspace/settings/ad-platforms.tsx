import { EmptyState, Group, SimpleGrid, Stack, Alert } from '@mantine/core'
import { IconSpeakerphone } from '@tabler/icons-react'
import { useSuspenseQueries, useSuspenseQuery } from '@tanstack/react-query'
import { linkOptions, Outlet } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { ChoiceLink } from '../../../components/ChoiceTile.tsx'
import { DataTable } from '../../../components/DataTable.tsx'
import { AddButtonLink, EmptyAddLink } from '../../../components/PageHeader.tsx'
import { ProviderLogo } from '../../../components/ProviderLogo.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RoutedDialog } from '../../../components/RoutedDialog.tsx'
import { RowLink } from '../../../components/RowLink.tsx'
import { BlockSkeleton, TableSkeleton } from '../../../components/Skeletons.tsx'
import { StatusIndicator } from '../../../components/StatusIndicator.tsx'
import type { SiteWorkspaceResource } from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsCatalogSuspenseQueryOptions,
  getSiteConnectionsListSuspenseQueryOptions,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { Route as listRoute } from '../../../routes/workspaces/$workspaceId/settings/ad-platforms.tsx'
import { Route as newRoute } from '../../../routes/workspaces/$workspaceId/settings/ad-platforms/new.tsx'
import { Route as newConnectionRoute } from '../../../routes/workspaces/$workspaceId/settings/ad-platforms/new_.$providerId.tsx'
import { Route as connectionRoute } from '../../../routes/workspaces/$workspaceId/settings/ad-platforms_/$connectionId.tsx'
import { catalogEntry } from '../../../utils/catalogEntry.ts'
import { can } from '../../../utils/permissions.ts'
import { workspaceOptions } from '../../../utils/workspace.ts'
import { NewAccountConnection } from './NewAccountConnection.tsx'
import { ProviderSetupNotice } from './ProviderSetupNotice.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

// Settings → Ad platforms: the Workspace's Connections to Ad platforms (ADR 0402).
export function AdPlatformsPage() {
  const { workspaceId } = listRoute.useParams()
  const { t } = useTranslation()
  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={t(($) => $.settings.adPlatforms.title)}
      description="adPlatforms"
      renderAdd={(workspace) =>
        can(workspace, 'integrations:manage') && (
          <AddButtonLink
            label={t(($) => $.settings.adPlatforms.add)}
            to={newRoute.to}
            params={{ workspaceId }}
            search
          />
        )
      }
    >
      {(workspace) => (
        <>
          <QueryBoundary
            fallback={<TableSkeleton />}
            errorTitle={t(($) => $.settings.connections.loadError)}
          >
            <ConnectionsTable workspace={workspace} />
          </QueryBoundary>
          <Outlet />
        </>
      )}
    </SettingsFrame>
  )
}

// The height of a row's text, so a logo does not make the row taller.
const ROW_LOGO = 20

function ConnectionsTable({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const workspaceId = workspace.id
  const options = getSiteConnectionsListSuspenseQueryOptions(workspaceId)
  const catalogOptions = getSiteConnectionsCatalogSuspenseQueryOptions(workspaceId)
  const [{ data: connections }, { data: catalog }] = useSuspenseQueries({
    queries: [options, catalogOptions],
  })
  // A Provider that is a Data source too has its Connections on both pages.
  const rows = connections.flatMap((connection) => {
    const entry = catalogEntry(catalog, connection.providerId)
    return entry?.adAudiences ? [{ connection, entry }] : []
  })
  const link = (connectionId: string) =>
    linkOptions({ to: connectionRoute.to, params: { workspaceId, connectionId } })
  return (
    <DataTable
      data={rows}
      getRowId={({ connection }) => connection.id}
      rowClick={{ link: ({ connection }) => link(connection.id) }}
      refreshQueryKey={options.queryKey}
      refreshAlsoQueryKeys={[catalogOptions.queryKey]}
      emptyState={
        <EmptyState title={t(($) => $.settings.adPlatforms.empty)}>
          {can(workspace, 'integrations:manage') && (
            <EmptyState.Actions>
              <EmptyAddLink
                label={t(($) => $.settings.adPlatforms.add)}
                to={newRoute.to}
                params={{ workspaceId }}
                search
              />
            </EmptyState.Actions>
          )}
        </EmptyState>
      }
      columns={[
        {
          id: 'name',
          header: t(($) => $.settings.connections.name),
          accessorFn: ({ connection }) => connection.name,
          cell: ({ row: { original } }) => (
            <RowLink link={link(original.connection.id)}>{original.connection.name}</RowLink>
          ),
        },
        {
          id: 'platform',
          header: t(($) => $.settings.adPlatforms.platform),
          accessorFn: ({ entry }) => entry.displayName,
          cell: ({ row: { original } }) => (
            <Group gap="xs" wrap="nowrap">
              <ProviderLogo
                entry={original.entry}
                workspaceId={workspaceId}
                fallbackIcon={IconSpeakerphone}
                size={ROW_LOGO}
              />
              {original.entry.displayName}
            </Group>
          ),
        },
        {
          id: 'status',
          header: t(($) => $.settings.dataSources.columns.status),
          cell: ({ row: { original } }) =>
            original.connection.paused ? (
              <StatusIndicator type="stopped">
                {t(($) => $.settings.dataSources.storePaused)}
              </StatusIndicator>
            ) : (
              '-'
            ),
        },
      ]}
    />
  )
}

// The Ad platforms a Connection can be added to, over the list (ADR 0348). It only picks: a choice
// opens that platform's form.
export function AdPlatformCatalogModal() {
  const { t } = useTranslation()
  const { workspaceId } = newRoute.useParams()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  return (
    <RoutedDialog
      list={listRoute.to}
      title={t(($) => $.settings.adPlatforms.add)}
      allowed={can(workspace, 'integrations:manage')}
    >
      {() => (
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.settings.providerCatalog.loadError)}
        >
          <AdPlatformChoices workspaceId={workspaceId} />
        </QueryBoundary>
      )}
    </RoutedDialog>
  )
}

function AdPlatformChoices({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const { data: catalog } = useSuspenseQuery(
    getSiteConnectionsCatalogSuspenseQueryOptions(workspaceId),
  )
  const platforms = catalog.filter((entry) => entry.adAudiences)
  if (platforms.length === 0) {
    return <Alert>{t(($) => $.settings.adPlatforms.none)}</Alert>
  }
  return (
    <SimpleGrid cols={1} spacing="sm">
      {platforms.map((entry) => (
        <ChoiceLink
          key={entry.providerId}
          to={newConnectionRoute.to}
          params={{ workspaceId, providerId: entry.providerId }}
          search
          logo={
            <ProviderLogo entry={entry} workspaceId={workspaceId} fallbackIcon={IconSpeakerphone} />
          }
          name={entry.displayName}
          description={entry.description}
        />
      ))}
    </SimpleGrid>
  )
}

// The dialog of a new Connection to one Ad platform, or why the Instance offers none.
export function NewAdPlatformConnectionModal() {
  const { t } = useTranslation()
  const { workspaceId, providerId } = newConnectionRoute.useParams()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  return (
    <RoutedDialog
      list={listRoute.to}
      title={t(($) => $.settings.adPlatforms.add)}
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

function NewConnection({
  workspaceId,
  providerId,
  onCancel,
}: {
  workspaceId: string
  providerId: string
  onCancel: () => void
}) {
  const { t } = useTranslation()
  const navigate = newConnectionRoute.useNavigate()
  const { data: catalog } = useSuspenseQuery(
    getSiteConnectionsCatalogSuspenseQueryOptions(workspaceId),
  )
  const entry = catalog.find((found) => found.providerId === providerId && found.adAudiences)
  if (!entry?.canAuthorizeAccount && !entry?.canCreateConnection) {
    return (
      <Stack>
        {entry ? (
          <ProviderSetupNotice entry={entry} adPlatform />
        ) : (
          <Alert>{t(($) => $.settings.adPlatforms.setupUnavailable)}</Alert>
        )}
      </Stack>
    )
  }
  return (
    <NewAccountConnection
      workspaceId={workspaceId}
      provider={entry}
      page="adPlatforms"
      onCancel={onCancel}
      onSaved={(connectionId) =>
        void navigate({
          to: connectionRoute.to,
          params: { workspaceId, connectionId },
          replace: true,
          ignoreBlocker: true,
        })
      }
    />
  )
}

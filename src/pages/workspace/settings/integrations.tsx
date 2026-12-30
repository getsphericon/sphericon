import { EmptyState, Group, Text } from '@mantine/core'
import { IconActivity, IconSettings } from '@tabler/icons-react'
import { useSuspenseQueries } from '@tanstack/react-query'
import { Outlet } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../../components/DataTable.tsx'
import { Icon } from '../../../components/Icon.tsx'
import { AddButtonLink, EmptyAddLink } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { MenuItemLink } from '../../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../../components/RowActionsMenu.tsx'
import { RowLink } from '../../../components/RowLink.tsx'
import { ROW_LOGO } from '../../../components/rowLogo.ts'
import { TableSkeleton } from '../../../components/Skeletons.tsx'
import { StatusIndicator } from '../../../components/StatusIndicator.tsx'
import type {
  SiteDataSourceSummary,
  SiteWorkspaceResource,
} from '../../../generated/site-orval/models.ts'
import { getSiteConnectionsCatalogSuspenseQueryOptions } from '../../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteDataSourcesListSuspenseQueryOptions } from '../../../generated/site-orval/site-data-sources/site-data-sources.ts'
import { Route as liveEventsRoute } from '../../../routes/workspaces/$workspaceId/live-events.tsx'
import { Route as integrationsRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations.tsx'
import { Route as newIntegrationRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations/new.tsx'
import { catalogEntry } from '../../../utils/catalogEntry.ts'
import { dataSourceLink, integrationConnectionLink } from '../../../utils/dataSourceLink.ts'
import { can } from '../../../utils/permissions.ts'
import { serviceUses } from '../../../utils/serviceUses.ts'
import type { ServiceUse } from '../../../utils/serviceUses.ts'
import { DataSourceLogo } from './DataSourceLogo.tsx'
import { ServiceUseBadges } from './ServiceUseBadges.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

// Settings → Integrations: the outside services in use that do not send (ADR 0422).
export function IntegrationsPage() {
  const { workspaceId } = integrationsRoute.useParams()
  const { t } = useTranslation()
  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={t(($) => $.settings.outsideServices.title)}
      description="integrations"
      renderAdd={(workspace) =>
        can(workspace, 'integrations:manage') && (
          <AddButtonLink
            label={t(($) => $.settings.outsideServices.add)}
            to={newIntegrationRoute.to}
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
            errorTitle={t(($) => $.settings.outsideServices.loadError)}
          >
            <IntegrationsTable workspace={workspace} />
          </QueryBoundary>
          <Outlet />
        </>
      )}
    </SettingsFrame>
  )
}

// A service with one Connection and nothing else is that Connection; any other has a page to choose
// from. An Event source input is counted too, and has no page of a Connection.
function serviceLink(workspaceId: string, summary: SiteDataSourceSummary) {
  const [connection] = summary.connectionActivity
  return connection && summary.connectionCount === 1
    ? integrationConnectionLink(workspaceId, summary.providerId, connection.connectionId)
    : dataSourceLink(workspaceId, summary.providerId)
}

function IntegrationsTable({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const workspaceId = workspace.id
  const summariesOptions = getSiteDataSourcesListSuspenseQueryOptions(workspaceId)
  const catalogOptions = getSiteConnectionsCatalogSuspenseQueryOptions(workspaceId)
  const [{ data: summaries }, { data: catalog }] = useSuspenseQueries({
    queries: [summariesOptions, catalogOptions],
  })
  const services = summaries.map((summary) => {
    const entry = catalogEntry(catalog, summary.providerId)
    return {
      summary,
      entry,
      name: entry?.displayName ?? summary.providerId,
      link: serviceLink(workspaceId, summary),
    }
  })

  return (
    <DataTable
      data={services}
      getRowId={({ summary }) => summary.providerId}
      rowClick={{ link: ({ link }) => link }}
      refreshQueryKey={summariesOptions.queryKey}
      refreshAlsoQueryKeys={[catalogOptions.queryKey]}
      emptyState={
        <EmptyState title={t(($) => $.settings.outsideServices.empty)}>
          {can(workspace, 'integrations:manage') && (
            <EmptyState.Actions>
              <EmptyAddLink
                label={t(($) => $.settings.outsideServices.add)}
                to={newIntegrationRoute.to}
                params={{ workspaceId }}
                search
              />
            </EmptyState.Actions>
          )}
        </EmptyState>
      }
      columns={[
        {
          accessorKey: 'name',
          header: t(($) => $.settings.outsideServices.service),
          cell: ({ row: { original } }) => (
            <Group gap="xs" wrap="nowrap">
              <DataSourceLogo entry={original.entry} workspaceId={workspaceId} size={ROW_LOGO} />
              <RowLink link={original.link}>{original.name}</RowLink>
            </Group>
          ),
        },
        {
          id: 'uses',
          header: t(($) => $.settings.outsideServices.usedFor),
          cell: ({ row }) => <ServiceUses uses={serviceUses(row.original.entry)} />,
        },
        {
          id: 'connections',
          header: t(($) => $.settings.eventSources.connections),
          accessorFn: ({ summary }) => summary.connectionCount,
          meta: { align: 'end' },
        },
        {
          id: 'lastActivity',
          header: t(($) => $.settings.dataSources.lastActivity),
          cell: ({
            row: {
              original: { summary },
            },
          }) =>
            summary.lastActivityAt ? (
              <RelativeTime value={summary.lastActivityAt} />
            ) : (
              t(($) => $.settings.dataSources.waitingForActivity)
            ),
        },
        {
          id: 'status',
          header: t(($) => $.settings.dataSources.columns.status),
          cell: ({ row }) => <ServiceStatus summary={row.original.summary} />,
        },
        {
          id: 'actions',
          header: t(($) => $.table.actions),
          meta: { type: 'actions' },
          cell: ({
            row: {
              original: { summary, link },
            },
          }) => (
            <RowActionsMenu>
              <MenuItemLink {...link} leftSection={<Icon icon={IconSettings} />}>
                {t(($) => $.settings.dataSources.openSetup)}
              </MenuItemLink>
              {summary.canViewLiveEvents && (
                <MenuItemLink
                  leftSection={<Icon icon={IconActivity} />}
                  to={liveEventsRoute.to}
                  params={{ workspaceId }}
                  search={{ source: summary.providerId }}
                >
                  {t(($) => $.liveEvents.title)}
                </MenuItemLink>
              )}
            </RowActionsMenu>
          ),
        },
      ]}
    />
  )
}

function ServiceUses({ uses }: { uses: ServiceUse[] }) {
  if (uses.length === 0) {
    return '-'
  }
  return (
    <Group gap="xs" wrap="nowrap" w="max-content">
      <ServiceUseBadges uses={uses} />
    </Group>
  )
}

function ServiceStatus({ summary }: { summary: SiteDataSourceSummary }) {
  const { t } = useTranslation()
  // A service that is off can still ask for a Member: a held store, or one whose reception is not set up.
  if (summary.disabled && summary.attentionCount === 0) {
    if (summary.needsSetupCount > 0) {
      return (
        <StatusIndicator
          type="notStarted"
          details={[t(($) => $.settings.connections.statusDetails.needsSetup)]}
        >
          {t(($) => $.settings.connections.status.needsSetup)}
        </StatusIndicator>
      )
    }
    return (
      <StatusIndicator type="stopped">{t(($) => $.settings.eventSources.disabled)}</StatusIndicator>
    )
  }
  return (
    <Group gap="xs" wrap="nowrap" w="max-content">
      <Text size="sm">
        {t(($) => $.settings.outsideServices.enabledCount, {
          enabled: summary.enabledCount,
          total: summary.connectionCount,
        })}
      </Text>
      {summary.attentionCount > 0 && (
        <StatusIndicator type="warning">
          {t(($) => $.settings.outsideServices.attentionCount, { count: summary.attentionCount })}
        </StatusIndicator>
      )}
    </Group>
  )
}

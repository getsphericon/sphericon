import { Badge, Group, Skeleton, Text } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconActivity, IconSettings } from '@tabler/icons-react'
import { useSuspenseQueries } from '@tanstack/react-query'
import { linkOptions } from '@tanstack/react-router'
import type { LinkOptions } from '@tanstack/react-router'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../../components/DataTable.tsx'
import { DetailsBadge } from '../../../components/DetailsBadge.tsx'
import { AddButton } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { MenuItemLink } from '../../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../../components/RowActionsMenu.tsx'
import { RowLink } from '../../../components/RowLink.tsx'
import { TableSkeleton } from '../../../components/Skeletons.tsx'
import type { SiteDataSourceSummary } from '../../../generated/site-orval/models.ts'
import { getSiteConnectionsCatalogSuspenseQueryOptions } from '../../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteDataSourcesListSuspenseQueryOptions } from '../../../generated/site-orval/site-data-sources/site-data-sources.ts'
import { useWebsiteActivity, websiteActivityOptions } from '../../../hooks/useWebsiteActivity.ts'
import { Route as liveEventsRoute } from '../../../routes/workspaces/$workspaceId/live-events.tsx'
import { Route as dataSourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/index.tsx'
import { Route as mobileRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/mobile.tsx'
import { Route as websiteRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/website.tsx'
import { dataSourceKind, dataSourceLink } from '../../../utils/dataSourceLink.ts'
import { DataSourceCatalog } from './DataSourceCatalog.tsx'
import { DataSourceLogo, OwnSourceLogo } from './DataSourceLogo.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

export function DataSourcesPage() {
  const { workspaceId } = dataSourcesRoute.useParams()
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure()

  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={t(($) => $.settings.dataSources.title)}
      renderAdd={() => <AddButton label={t(($) => $.settings.dataSources.add)} onClick={open} />}
    >
      {(workspace) => (
        <>
          <DataSourceCatalog workspaceId={workspaceId} opened={opened} onClose={close} />
          <QueryBoundary
            fallback={<TableSkeleton />}
            errorTitle={t(($) => $.settings.dataSources.loadError)}
          >
            <DataSourcesTable workspaceId={workspace.id} />
          </QueryBoundary>
        </>
      )}
    </SettingsFrame>
  )
}

interface DataSource {
  id: string
  name: string
  logo: ReactNode
  link: LinkOptions
  connectionCount?: number
  status: ReactNode
  lastActivity: ReactNode
  liveEventsSource?: string
}

// The height of a row's text, so a logo does not make the row taller.
const ROW_LOGO = 20

function DataSourcesTable({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const path = { workspaceId }
  const summariesOptions = getSiteDataSourcesListSuspenseQueryOptions(path.workspaceId)
  const catalogOptions = getSiteConnectionsCatalogSuspenseQueryOptions(path.workspaceId)
  const [{ data: summaries }, { data: catalog }] = useSuspenseQueries({
    queries: [summariesOptions, catalogOptions],
  })
  const providers = new Map(catalog.map((entry) => [entry.providerId, entry]))
  const website: DataSource = {
    id: 'website',
    name: t(($) => $.settings.dataSources.website),
    logo: <OwnSourceLogo source="website" size={ROW_LOGO} />,
    link: linkOptions({ to: websiteRoute.to, params: path }),
    status: <WebsiteStatus workspaceId={workspaceId} />,
    lastActivity: <WebsiteLastActivity workspaceId={workspaceId} />,
    liveEventsSource: 'browser',
  }
  // Mobile apps send to the same collect endpoint as the browser tracker, and an event does not say
  // which of the two it came from, so the row has no activity of its own.
  const mobile: DataSource = {
    id: 'mobile',
    name: t(($) => $.settings.dataSources.mobileApp),
    logo: <OwnSourceLogo source="mobile" size={ROW_LOGO} />,
    link: linkOptions({ to: mobileRoute.to, params: path }),
    status: '–',
    lastActivity: '–',
  }
  const services = summaries.map((summary): DataSource => {
    const entry = providers.get(summary.providerId)
    const defaultKind = summary.canViewLiveEvents ? 'platform' : 'store'
    const kind = (entry && dataSourceKind(entry)) ?? defaultKind
    return {
      id: `provider-${summary.providerId}`,
      name: entry?.displayName ?? summary.providerId,
      logo: <DataSourceLogo entry={entry} workspaceId={workspaceId} kind={kind} size={ROW_LOGO} />,
      link: dataSourceLink(workspaceId, summary.providerId, kind),
      connectionCount: summary.connectionCount,
      status: <ServiceStatus summary={summary} />,
      lastActivity: summary.lastActivityAt ? (
        <RelativeTime value={summary.lastActivityAt} />
      ) : (
        t(($) => $.settings.dataSources.waitingForActivity)
      ),
      ...(summary.canViewLiveEvents ? { liveEventsSource: summary.providerId } : {}),
    }
  })

  return (
    <DataTable
      striped
      data={[website, mobile, ...services]}
      getRowId={(source) => source.id}
      rowClick={{ link: (source) => source.link }}
      refreshQueryKey={summariesOptions.queryKey}
      refreshAlsoQueryKeys={[catalogOptions.queryKey, websiteActivityOptions(workspaceId).queryKey]}
      columns={[
        {
          accessorKey: 'name',
          header: t(($) => $.settings.dataSources.columns.source),
          cell: ({ row: { original: source } }) => (
            <Group gap="xs" wrap="nowrap">
              {source.logo}
              <RowLink link={source.link}>{source.name}</RowLink>
            </Group>
          ),
        },
        {
          accessorKey: 'connectionCount',
          header: t(($) => $.settings.eventSources.connections),
          cell: ({ row }) => row.original.connectionCount ?? '–',
        },
        {
          id: 'lastActivity',
          header: t(($) => $.settings.dataSources.lastActivity),
          cell: ({ row }): ReactNode => row.original.lastActivity,
        },
        {
          id: 'status',
          header: t(($) => $.settings.dataSources.columns.status),
          cell: ({ row }): ReactNode => row.original.status,
        },
        {
          id: 'actions',
          header: t(($) => $.table.actions),
          meta: { type: 'actions' },
          cell: ({ row: { original: source } }) => (
            <RowActionsMenu>
              <MenuItemLink {...source.link} leftSection={<IconSettings size={16} />}>
                {t(($) => $.settings.dataSources.openSetup)}
              </MenuItemLink>
              {source.liveEventsSource && (
                <MenuItemLink
                  leftSection={<IconActivity size={16} />}
                  to={liveEventsRoute.to}
                  params={path}
                  search={{ source: source.liveEventsSource }}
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

function ServiceStatus({ summary }: { summary: SiteDataSourceSummary }) {
  const { t } = useTranslation()
  if (summary.disabled) {
    return (
      <Badge variant="light" color="gray">
        {t(($) => $.settings.eventSources.disabled)}
      </Badge>
    )
  }
  return (
    <Group gap="xs" wrap="nowrap" w="max-content">
      <Text size="sm">
        {t(($) => $.settings.dataSources.enabledCount, {
          enabled: summary.enabledCount,
          total: summary.connectionCount,
        })}
      </Text>
      {summary.attentionCount > 0 && (
        <Badge variant="light" color="yellow">
          {t(($) => $.settings.dataSources.attentionCount, { count: summary.attentionCount })}
        </Badge>
      )}
    </Group>
  )
}

function WebsiteStatus({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const activity = useWebsiteActivity(workspaceId)
  if (activity.isPending) {
    return <Skeleton height={20} width={120} />
  }
  if (activity.isError) {
    return (
      <Text size="sm" c="dimmed">
        {t(($) => $.settings.installStatusUnavailable)}
      </Text>
    )
  }
  return activity.data.items.length > 0 ? (
    <Badge variant="light" color="teal">
      {t(($) => $.settings.dataSources.websiteReceiving)}
    </Badge>
  ) : (
    <DetailsBadge
      variant="light"
      color="gray"
      details={[t(($) => $.settings.installStatusWaiting)]}
    >
      {t(($) => $.settings.dataSources.websiteQuiet)}
    </DetailsBadge>
  )
}

function WebsiteLastActivity({ workspaceId }: { workspaceId: string }) {
  const activity = useWebsiteActivity(workspaceId)
  const [latest] = activity.data?.items ?? []
  return latest ? <RelativeTime value={latest.receivedAt} /> : '–'
}

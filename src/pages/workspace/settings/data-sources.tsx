import { Badge, Box, Group, Skeleton, Stack, Text } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useQuery, useSuspenseQueries } from '@tanstack/react-query'
import { linkOptions } from '@tanstack/react-router'
import type { LinkOptions } from '@tanstack/react-router'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../../components/DataTable.tsx'
import { DetailsBadge } from '../../../components/DetailsBadge.tsx'
import { AddButton } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { RowLink } from '../../../components/RowLink.tsx'
import { TableSkeleton } from '../../../components/Skeletons.tsx'
import {
  siteAttentionGetOptions,
  siteConnectionsCatalogOptions,
  siteConnectionsListOptions,
  siteConnectionsListStoreOrderEventsOptions,
  siteEventSourcesListOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type {
  ConnectionResource,
  SiteWorkspaceResource,
  SiteEventSourceResource,
} from '../../../generated/site/types.gen.ts'
import { useWebsiteActivity, websiteActivityOptions } from '../../../hooks/useWebsiteActivity.ts'
import { Route as dataSourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/index.tsx'
import { Route as platformInputRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/platforms/$platform_.$inputId.tsx'
import { Route as storeSourceRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/stores/$connectionId.tsx'
import { Route as websiteRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/website.tsx'
import { can } from '../../../utils/permissions.ts'
import { SHOPIFY_PROVIDER_ID } from '../../../utils/providerIds.ts'
import { isStoreProvider } from '../../../utils/storeProvider.ts'
import { DataSourceCatalog } from './DataSourceCatalog.tsx'
import { DataSourceLogo, OwnSourceLogo } from './DataSourceLogo.tsx'
import { EventSourceStatus } from './EventSourceStatus.tsx'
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
            <DataSourcesTable workspace={workspace} />
          </QueryBoundary>
        </>
      )}
    </SettingsFrame>
  )
}

// A row of the table. The sources are of three kinds with no common resource, so each says what
// its cells show.
interface DataSource {
  id: string
  name: string
  type: string
  logo: ReactNode
  link: LinkOptions
  status: ReactNode
  lastActivity: ReactNode
}

// The height of a row's text, so a logo does not make the row taller.
const ROW_LOGO = 20

const storeActivityOptions = (workspaceId: string, connectionId: string) =>
  siteConnectionsListStoreOrderEventsOptions({ path: { workspaceId, id: connectionId } })

function sourcePriority(input: SiteEventSourceResource) {
  if (input.archivedAt !== null) {
    return 0
  }
  if (input.enabled && input.keyPrefix !== null) {
    return 3
  }
  return input.keyPrefix === null ? 1 : 2
}

function DataSourcesTable({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const workspaceId = workspace.id
  const path = { workspaceId }
  const connectionsOptions = siteConnectionsListOptions({ path })
  const eventSourcesOptions = siteEventSourcesListOptions({ path })
  const [{ data: connections }, { data: catalog }, { data: eventSources }] = useSuspenseQueries({
    queries: [connectionsOptions, siteConnectionsCatalogOptions({ path }), eventSourcesOptions],
  })
  const canReadOrders = can(workspace, 'integrations:manage')
  const providers = new Map(catalog.map((entry) => [entry.providerId, entry]))

  const website: DataSource = {
    id: 'website',
    name: t(($) => $.settings.dataSources.website),
    type: t(($) => $.settings.dataSources.websiteType),
    logo: <OwnSourceLogo source="website" size={ROW_LOGO} />,
    link: linkOptions({ to: websiteRoute.to, params: path }),
    status: <WebsiteStatus workspaceId={workspaceId} />,
    lastActivity: <WebsiteLastActivity workspaceId={workspaceId} />,
  }
  const platformSummary = new Map<string, SiteEventSourceResource>()
  for (const input of eventSources) {
    const current = platformSummary.get(input.platform)
    if (
      !current ||
      sourcePriority(input) > sourcePriority(current) ||
      (sourcePriority(input) === sourcePriority(current) &&
        (input.lastDeliveredAt ?? '') > (current.lastDeliveredAt ?? ''))
    ) {
      platformSummary.set(input.platform, input)
    }
  }
  const platforms = Array.from(platformSummary.values(), (source): DataSource => {
    const entry = providers.get(source.platform)
    return {
      id: `platform-${source.id}`,
      name: entry?.displayName ?? source.platform,
      type: t(($) => $.settings.dataSources.customerDataPlatform),
      logo: (
        <DataSourceLogo entry={entry} workspaceId={workspaceId} kind="platform" size={ROW_LOGO} />
      ),
      link: linkOptions({
        to: platformInputRoute.to,
        params: { workspaceId, platform: source.platform, inputId: source.inputId },
      }),
      status: (
        <EventSourceStatus
          workspaceId={workspaceId}
          source={source}
          available={entry?.eventSourceAvailable === true}
        />
      ),
      lastActivity:
        source.lastDeliveredAt === null ? '-' : <RelativeTime value={source.lastDeliveredAt} />,
    }
  })
  const stores = connections.flatMap((store) => {
    const provider = providers.get(store.providerId)
    if (!provider || !isStoreProvider(provider)) {
      return []
    }
    const tracksOrders =
      provider.providerId === SHOPIFY_PROVIDER_ID &&
      provider.capabilities.includes('businessEvents')
    return [{ store, provider, tracksOrders, showsOrders: tracksOrders && canReadOrders }]
  })
  const storeRows = stores.map(({ store, provider, tracksOrders, showsOrders }): DataSource => ({
    id: `store-${store.id}`,
    name: store.name,
    type: provider.displayName,
    logo: (
      <DataSourceLogo entry={provider} workspaceId={workspaceId} kind="store" size={ROW_LOGO} />
    ),
    link: linkOptions({
      to: storeSourceRoute.to,
      params: { workspaceId, connectionId: store.id },
    }),
    status: <StoreStatus store={store} tracksOrders={tracksOrders} />,
    lastActivity: showsOrders ? (
      <StoreLastActivity workspaceId={workspaceId} connectionId={store.id} />
    ) : (
      '-'
    ),
  }))

  return (
    <DataTable
      striped
      data={[website, ...platforms, ...storeRows]}
      getRowId={(source) => source.id}
      rowClick={{ link: (source) => source.link }}
      refreshQueryKey={connectionsOptions.queryKey}
      refreshAlsoQueryKeys={[
        eventSourcesOptions.queryKey,
        siteAttentionGetOptions({ path }).queryKey,
        websiteActivityOptions(workspaceId).queryKey,
        ...stores.map(({ store }) => storeActivityOptions(workspaceId, store.id).queryKey),
      ]}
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
        { accessorKey: 'type', header: t(($) => $.settings.dataSources.columns.type) },
        {
          id: 'status',
          header: t(($) => $.settings.dataSources.columns.status),
          // As wide as its words: a badge cuts them on a narrow screen before the table scrolls.
          cell: ({ row }) => <Box w="max-content">{row.original.status}</Box>,
        },
        {
          id: 'lastActivity',
          header: t(($) => $.settings.dataSources.lastActivity),
          cell: ({ row }): ReactNode => row.original.lastActivity,
        },
      ]}
    />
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
  return latest ? <RelativeTime value={latest.receivedAt} /> : '-'
}

function StoreStatus({
  store,
  tracksOrders,
}: {
  store: ConnectionResource
  tracksOrders: boolean
}) {
  const { t } = useTranslation()
  if (store.paused) {
    return (
      <Badge variant="light" color="gray">
        {t(($) => $.settings.dataSources.storePaused)}
      </Badge>
    )
  }
  if (!tracksOrders) {
    return '-'
  }
  return {
    active: (
      <Badge variant="light" color="teal">
        {t(($) => $.settings.store.receivingOrders)}
      </Badge>
    ),
    inactive: (
      <Badge variant="light" color="gray">
        {t(($) => $.settings.store.ordersInactive)}
      </Badge>
    ),
    registering: <NeedsRetry reason={t(($) => $.settings.store.registrationPending)} />,
    releasing: <NeedsRetry reason={t(($) => $.settings.store.releasePending)} />,
  }[store.orderSubscriptionState]
}

function NeedsRetry({ reason }: { reason: string }) {
  const { t } = useTranslation()
  return (
    <DetailsBadge variant="light" color="yellow" details={[reason]}>
      {t(($) => $.settings.dataSources.storeNeedsRetry)}
    </DetailsBadge>
  )
}

// The store's latest order event and what came of it. The history and its errors are on the
// store's page.
function StoreLastActivity({
  workspaceId,
  connectionId,
}: {
  workspaceId: string
  connectionId: string
}) {
  const { t } = useTranslation()
  const activity = useQuery(storeActivityOptions(workspaceId, connectionId))
  if (activity.isPending) {
    return <Skeleton height={20} width={120} />
  }
  if (activity.isError) {
    return (
      <Text size="sm" c="dimmed">
        {t(($) => $.settings.dataSources.activityUnavailable)}
      </Text>
    )
  }
  const [latest] = activity.data.items
  return latest ? (
    <Stack gap={0}>
      <RelativeTime value={latest.receivedAt} />
      <Text size="xs" c="dimmed">
        {t(($) => $.settings.orderEvents.outcomes[latest.outcome])}
      </Text>
    </Stack>
  ) : (
    '-'
  )
}

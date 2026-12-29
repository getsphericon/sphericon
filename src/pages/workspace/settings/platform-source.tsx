import { Alert, Box, Code, EmptyState, Group, Stack, Switch, Text, Title } from '@mantine/core'
import { IconEye, IconPencil } from '@tabler/icons-react'
import { queryOptions, useSuspenseQueries } from '@tanstack/react-query'
import { linkOptions, Outlet, useMatch } from '@tanstack/react-router'
import type { LinkOptions } from '@tanstack/react-router'
import { useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../../components/DataTable.tsx'
import { Icon } from '../../../components/Icon.tsx'
import { AddButtonLink, EmptyAddLink, PageHeader } from '../../../components/PageHeader.tsx'
import { ProviderGuide } from '../../../components/ProviderGuide.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { ResourceActionsMenu } from '../../../components/ResourceActionsMenu.tsx'
import { RoutedDialog } from '../../../components/RoutedDialog.tsx'
import { AnchorLink, MenuItemLink } from '../../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../../components/RowActionsMenu.tsx'
import { RowLink } from '../../../components/RowLink.tsx'
import { PageSkeleton } from '../../../components/Skeletons.tsx'
import type {
  SiteEventSourceUrls,
  SiteEventSourceResource,
  SiteProviderCatalogEntry,
  SiteWorkspaceResource,
} from '../../../generated/site-orval/models.ts'
import { getSiteAttentionGetSuspenseQueryOptions } from '../../../generated/site-orval/site-attention/site-attention.ts'
import { getSiteConnectionsCatalogSuspenseQueryOptions } from '../../../generated/site-orval/site-connections/site-connections.ts'
import {
  getSiteEventSourcesListSuspenseQueryOptions,
  useSiteEventSourcesUpdate,
} from '../../../generated/site-orval/site-event-sources/site-event-sources.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { Route as liveEventsRoute } from '../../../routes/workspaces/$workspaceId/live-events.tsx'
import { Route as dataSourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources.tsx'
import { Route as platformRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform.tsx'
import { Route as connectionRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform/connections/$connectionId.tsx'
import { Route as inputRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform/inputs/$inputId.tsx'
import { Route as newInputRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform/inputs/new.tsx'
import { dataSourceEntry, takesWarehouseFeed } from '../../../utils/catalogEntry.ts'
import { dataSourceKind } from '../../../utils/dataSourceLink.ts'
import { can } from '../../../utils/permissions.ts'
import { workspaceOptions } from '../../../utils/workspace.ts'
import { ApiEventAuthentication } from './ApiEventAuthentication.tsx'
import { ApiEventSample } from './ApiEventSample.tsx'
import { DataSourceLogo } from './DataSourceLogo.tsx'
import { EventSourceInputActions } from './EventSourceInputActions.tsx'
import type { EventSourceInputPath } from './EventSourceInputActions.tsx'
import { EventSourceStatus } from './EventSourceStatus.tsx'
import { IssuedInputKeyProvider } from './IssuedInputKey.tsx'
import { PlatformInputNameAction } from './PlatformInputNameAction.tsx'
import { PlatformSetup, PlatformTestEndpoints } from './PlatformSetup.tsx'
import { PreviousKeyMetadata } from './PreviousKeyMetadata.tsx'
import { ProviderSetupNotice } from './ProviderSetupNotice.tsx'
import { StoreConnections } from './StoreConnections.tsx'
import { useShowIssuedKey } from './useShowIssuedKey.ts'

export function PlatformSourcePage() {
  const { t } = useTranslation()
  const { workspaceId, platform } = platformRoute.useParams()
  return (
    <QueryBoundary
      key={JSON.stringify([workspaceId, platform])}
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.settings.eventSources.loadError)}
    >
      <PlatformSource workspaceId={workspaceId} platform={platform} />
    </QueryBoundary>
  )
}

interface PlatformAddress {
  workspaceId: string
  platform: string
}

type PlatformProps = PlatformAddress & {
  entry: SiteProviderCatalogEntry | undefined
  inputs: SiteEventSourceResource[]
  canManage: boolean
}

// The page of the platform and its inputs, as the page and the input's dialog over it read them.
function usePlatform({ workspaceId, platform }: PlatformAddress) {
  const [{ data: workspace }, { data: catalog }, { data: sources }] = useSuspenseQueries({
    queries: [
      workspaceOptions(workspaceId),
      getSiteConnectionsCatalogSuspenseQueryOptions(workspaceId),
      queryOptions({
        ...getSiteEventSourcesListSuspenseQueryOptions(workspaceId),
        refetchInterval: (query) =>
          query.state.data?.some((source) => source.platform === platform && source.previousKey)
            ? 60_000
            : false,
      }),
    ],
  })
  const entry = dataSourceEntry(catalog, platform)
  const inputs = sources.filter((candidate) => candidate.platform === platform)
  return { workspace, entry, inputs }
}

function PlatformSource({ workspaceId, platform }: PlatformAddress) {
  const { t } = useTranslation()
  const { workspace, entry, inputs } = usePlatform({ workspaceId, platform })
  if (!workspace || (!entry && inputs.length === 0)) {
    return <Alert>{t(($) => $.settings.eventSources.platformNotFound)}</Alert>
  }
  return (
    <PlatformOverview
      workspaceId={workspaceId}
      platform={platform}
      entry={entry}
      inputs={inputs}
      canManage={can(workspace, 'event_sources:manage')}
      workspace={workspace}
    />
  )
}

function PlatformOverview({
  workspaceId,
  platform,
  entry,
  inputs,
  canManage,
  workspace,
}: PlatformProps & { workspace: SiteWorkspaceResource }) {
  const available = entry?.eventSourceSetup === 'eventSource'
  const reception = entry?.dataSource?.receiveEvents
  const forwarded = reception?.mode === 'forwarded' || inputs.length > 0
  const canAdd = canManage && entry?.canAddEventSourceInput === true

  return (
    <IssuedInputKeyProvider inputs={inputs} canManage={canManage}>
      <Stack>
        <PlatformHeader workspaceId={workspaceId} platform={platform} entry={entry}>
          {canAdd && inputs.some((input) => input.state !== 'archived') && (
            <AddInputLink workspaceId={workspaceId} platform={platform} />
          )}
        </PlatformHeader>
        {forwarded && (
          <PlatformInputs
            workspaceId={workspaceId}
            platform={platform}
            inputs={inputs}
            canAdd={canAdd}
            canManage={canManage}
            available={available}
          />
        )}
        <PlatformStores workspace={workspace} entry={entry} hasInputs={inputs.length > 0} />
        <DataSourceInstructions
          entry={entry}
          workspace={workspace}
          forwarded={forwarded}
          available={available}
        />
        <Outlet />
      </Stack>
    </IssuedInputKeyProvider>
  )
}

// The store connections of a platform that has accounts of its own.
function PlatformStores({
  workspace,
  entry,
  hasInputs,
}: Pick<PlatformProps, 'entry'> & { workspace: SiteWorkspaceResource; hasInputs: boolean }) {
  const { t } = useTranslation()
  // The table stays under the dialog of a Connection, so closing finds its row.
  const connectionOpen = useMatch({ from: connectionRoute.id, shouldThrow: false }) !== undefined
  if (!entry || !hasAccounts(entry, hasInputs, connectionOpen)) {
    return null
  }
  return (
    <Stack gap="xs">
      <PageHeader order={2} title={t(($) => $.settings.store.connections)} />
      <StoreConnections workspace={workspace} provider={entry} />
    </Stack>
  )
}

function hasAccounts(entry: SiteProviderCatalogEntry, hasInputs: boolean, connectionOpen: boolean) {
  if (dataSourceKind(entry) === 'guide') {
    return false
  }
  const reception = entry.dataSource?.receiveEvents
  return Boolean(
    entry.setupKind === 'oauth' ||
    reception?.mode === 'direct' ||
    entry.dataSource?.importStreams.length ||
    entry.dataSource?.subscriptionTopics.length ||
    takesWarehouseFeed(entry) ||
    connectionOpen,
  )
}

function PlatformInputs({
  workspaceId,
  platform,
  inputs,
  canAdd,
  canManage,
  available,
}: Pick<PlatformProps, 'workspaceId' | 'platform' | 'inputs' | 'canManage'> & {
  canAdd: boolean
  available: boolean
}) {
  const { t } = useTranslation()
  const [showArchived, setShowArchived] = useState(false)
  const kept = inputs.filter((input) => input.state !== 'archived')
  const archived = inputs.filter((input) => input.state === 'archived')
  const link = (input: SiteEventSourceResource) =>
    linkOptions({
      to: inputRoute.to,
      params: { workspaceId, platform, inputId: input.inputId },
      resetScroll: false,
    })
  return (
    <DataTable
      attributes={{
        table: { 'aria-label': t(($) => $.settings.eventSources.connections) },
      }}
      data={showArchived ? archived : kept}
      toolbarFilter={
        (archived.length > 0 || showArchived) && (
          <Switch
            label={t(($) => $.settings.eventSources.archivedInputs)}
            checked={showArchived}
            onChange={(event) => setShowArchived(event.currentTarget.checked)}
          />
        )
      }
      noMatch={{ active: showArchived, onClear: () => setShowArchived(false) }}
      getRowId={(input) => input.inputId}
      rowClick={{ link }}
      search={false}
      refreshQueryKey={getSiteEventSourcesListSuspenseQueryOptions(workspaceId).queryKey}
      refreshAlsoQueryKeys={[
        getSiteConnectionsCatalogSuspenseQueryOptions(workspaceId).queryKey,
        getSiteAttentionGetSuspenseQueryOptions(workspaceId).queryKey,
      ]}
      emptyState={
        <EmptyState title={t(($) => $.settings.eventSources.noConnections)}>
          {canAdd && (
            <EmptyState.Actions>
              <EmptyAddLink
                label={t(($) => $.settings.eventSources.addConnection)}
                to={newInputRoute.to}
                params={{ workspaceId, platform }}
                search
              />
            </EmptyState.Actions>
          )}
        </EmptyState>
      }
      columns={[
        {
          accessorKey: 'inputName',
          header: t(($) => $.settings.eventSources.inputName),
          cell: ({ row: { original } }) => (
            <RowLink link={link(original)}>{original.inputName}</RowLink>
          ),
        },
        {
          accessorKey: 'lastDeliveredAt',
          header: t(($) => $.settings.dataSources.lastActivity),
          cell: ({ row: { original } }) => <DeliveryActivity source={original} />,
        },
        {
          id: 'status',
          header: t(($) => $.settings.dataSources.columns.status),
          cell: ({ row: { original } }) => (
            <Box w="max-content">
              <EventSourceStatus
                workspaceId={workspaceId}
                source={original}
                available={available}
              />
            </Box>
          ),
        },
        {
          id: 'actions',
          header: t(($) => $.table.actions),
          meta: { type: 'actions' },
          cell: ({ row: { original } }) => (
            <PlatformInputRowActions
              path={{ workspaceId, inputId: original.inputId }}
              source={original}
              canManage={canManage}
              link={link(original)}
            />
          ),
        },
      ]}
    />
  )
}

function AddInputLink({ workspaceId, platform }: PlatformAddress) {
  const { t } = useTranslation()
  return (
    <AddButtonLink
      label={t(($) => $.settings.eventSources.addConnection)}
      to={newInputRoute.to}
      params={{ workspaceId, platform }}
      search
      resetScroll={false}
    />
  )
}

function DataSourceInstructions({
  entry,
  workspace,
  forwarded,
  available,
}: {
  entry: SiteProviderCatalogEntry | undefined
  workspace: SiteWorkspaceResource
  forwarded: boolean
  available: boolean
}) {
  if (forwarded) {
    return (
      <>
        {!available && <ProviderSetupNotice entry={entry} task="eventSource" />}
        <PlatformSetup entry={entry} />
      </>
    )
  }

  return (
    <>
      <ProviderGuide entry={entry} />
      {entry && dataSourceKind(entry) === 'guide' && (
        <>
          <ApiEventAuthentication workspaceId={workspace.id} />
          <ApiEventSample format="http" apiUrl={workspace.apiUrl} />
        </>
      )}
    </>
  )
}

function PlatformInputRowActions({
  path,
  source,
  canManage,
  link,
}: {
  path: EventSourceInputPath
  source: SiteEventSourceResource
  canManage: boolean
  link: LinkOptions
}) {
  const { t } = useTranslation()
  return (
    <RowActionsMenu>
      <MenuItemLink
        leftSection={<Icon icon={IconEye} />}
        to={liveEventsRoute.to}
        params={{ workspaceId: path.workspaceId }}
        search={{ inputId: path.inputId }}
      >
        {t(($) => $.liveEvents.title)}
      </MenuItemLink>
      <MenuItemLink
        leftSection={canManage ? <Icon icon={IconPencil} /> : <Icon icon={IconEye} />}
        {...link}
      >
        {canManage
          ? t(($) => $.actions.edit)
          : t(($) => $.settings.eventSources.connectionSettings)}
      </MenuItemLink>
      {canManage && <EventSourceInputActions path={path} source={source} />}
    </RowActionsMenu>
  )
}

// The dialog of an input over its platform's page, at an address of its own (ADR 0348). An input
// of another platform, or one that is gone, is not found.
export function PlatformInputModal() {
  const { t } = useTranslation()
  return (
    <QueryBoundary fallback={null} errorTitle={t(($) => $.settings.eventSources.loadError)}>
      <PlatformInputDialog />
    </QueryBoundary>
  )
}

function PlatformInputDialog() {
  const { t } = useTranslation()
  const { workspaceId, platform, inputId } = inputRoute.useParams()
  const { workspace, entry, inputs } = usePlatform({ workspaceId, platform })
  const source = inputs.find((input) => input.inputId === inputId)
  return (
    <RoutedDialog
      list={platformRoute.to}
      title={source?.inputName ?? t(($) => $.settings.eventSources.connectionSettings)}
      returnFocus
    >
      {() =>
        source && workspace ? (
          <PlatformInput
            key={source.inputId}
            workspaceId={workspaceId}
            canManage={can(workspace, 'event_sources:manage')}
            source={source}
            available={entry?.eventSourceSetup === 'eventSource'}
            urls={entry?.eventSourceUrls}
          />
        ) : (
          <Alert>{t(($) => $.settings.eventSources.platformNotFound)}</Alert>
        )
      }
    </RoutedDialog>
  )
}

function PlatformInput({
  workspaceId,
  canManage,
  source,
  available,
  urls,
}: Pick<PlatformProps, 'workspaceId' | 'canManage'> & {
  source: SiteEventSourceResource
  available: boolean
  urls: SiteEventSourceUrls | undefined
}) {
  const { t } = useTranslation()
  const archived = source.state === 'archived'
  const path = { workspaceId, inputId: source.inputId }

  return (
    <Stack>
      <Group gap="lg">
        <EventSourceStatus workspaceId={workspaceId} source={source} available={available} />
        <DeliveryActivity source={source} />
        <AnchorLink
          size="sm"
          to={liveEventsRoute.to}
          params={{ workspaceId }}
          search={{ inputId: source.inputId }}
        >
          {t(($) => $.liveEvents.title)}
        </AnchorLink>
      </Group>
      {canManage && (
        <Group>
          {!archived && <PlatformInputNameAction path={path} source={source} />}
          <ResourceActionsMenu label={t(($) => $.settings.eventSources.actions)}>
            <EventSourceInputActions path={path} source={source} />
          </ResourceActionsMenu>
        </Group>
      )}
      {archived && <Alert>{t(($) => $.settings.eventSources.archivedDescription)}</Alert>}
      <InputKeyMetadata source={source} />
      <ServerOnlySwitch path={path} source={source} canManage={canManage && !archived} />
      {urls && source.state === 'active' && source.keyPrefix && (
        <PlatformInputDiagnostics urls={urls} name={source.inputName} />
      )}
    </Stack>
  )
}

function PlatformInputDiagnostics({ urls, name }: { urls: SiteEventSourceUrls; name: string }) {
  const { t } = useTranslation()
  return (
    <Stack gap="xs">
      <Title order={2}>{t(($) => $.settings.eventSources.testSetup)}</Title>
      <Text size="sm">{t(($) => $.settings.eventSources.inputTestAuthorization, { name })}</Text>
      <Text size="sm">
        <Code>{'Authorization: Bearer <key>'}</Code>
      </Text>
      <PlatformTestEndpoints urls={urls} />
    </Stack>
  )
}

function PlatformHeader({
  workspaceId,
  platform,
  entry,
  children,
}: Pick<PlatformProps, 'workspaceId' | 'platform' | 'entry'> & { children: ReactNode }) {
  const { t } = useTranslation()
  return (
    <PageHeader
      title={entry?.displayName ?? platform}
      trail={
        <AnchorLink to={dataSourcesRoute.to} params={{ workspaceId }}>
          {t(($) => $.settings.dataSources.title)}
        </AnchorLink>
      }
      leftSection={<DataSourceLogo entry={entry} workspaceId={workspaceId} />}
    >
      {children}
    </PageHeader>
  )
}

function DeliveryActivity({ source }: { source: SiteEventSourceResource }) {
  const { t } = useTranslation()
  if (source.lastDeliveredAt) {
    return (
      <Text size="sm">
        {t(($) => $.settings.eventSources.lastDelivered)}{' '}
        <RelativeTime value={source.lastDeliveredAt} />
      </Text>
    )
  }
  return (
    <Text size="sm">
      {source.state === 'active' && source.keyPrefix
        ? t(($) => $.settings.eventSources.waitingForEvents)
        : t(($) => $.settings.eventSources.neverDelivered)}
    </Text>
  )
}

function InputKeyMetadata({ source }: { source: SiteEventSourceResource }) {
  return (
    <>
      {source.keyPrefix && <KeyMetadata source={source} prefix={source.keyPrefix} />}
      {source.previousKey && (
        <PreviousKeyMetadata key={source.previousKey.prefix} previousKey={source.previousKey} />
      )}
    </>
  )
}

function KeyMetadata({ source, prefix }: { source: SiteEventSourceResource; prefix: string }) {
  const { t } = useTranslation()
  return (
    <Stack gap="xs">
      <Text size="sm">{t(($) => $.settings.eventSources.keyPrefix, { prefix })}</Text>
      {source.keyIssuedAt !== null && (
        <Text size="sm">
          {t(($) => $.settings.eventSources.keyIssued)} <RelativeTime value={source.keyIssuedAt} />
        </Text>
      )}
      <Text size="sm">
        {source.keyExpiresAt === null ? (
          t(($) => $.settings.eventSources.keyNoExpiry)
        ) : (
          <>
            {t(($) => $.settings.eventSources.keyExpires)}{' '}
            <RelativeTime value={source.keyExpiresAt} />
          </>
        )}
      </Text>
      <Text size="sm">
        {source.keyLastUsedAt === null ? (
          t(($) => $.settings.eventSources.keyNotUsed)
        ) : (
          <>
            {t(($) => $.settings.eventSources.keyLastUsed)}{' '}
            <RelativeTime value={source.keyLastUsedAt} />
          </>
        )}
      </Text>
    </Stack>
  )
}

function ServerOnlySwitch({
  path,
  source,
  canManage,
}: {
  path: EventSourceInputPath
  source: SiteEventSourceResource
  canManage: boolean
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const confirm = useConfirmation()
  const showKey = useShowIssuedKey()
  const declare = useSiteEventSourcesUpdate({
    mutation: {
      gcTime: 0,
      onSuccess: (data) => {
        if (data.key) {
          showKey({ key: data.key, resource: data.resource })
          // The switch stays mounted, so its mutation would hold the Key in the client's cache.
          declare.reset()
        }
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.eventSources.serverOnlyError),
        ),
    },
  })
  const changeTrust = (serverOnly: boolean) =>
    declare.mutate({
      workspaceId: path.workspaceId,
      inputId: path.inputId,
      data: { name: source.inputName, serverOnly },
    })

  if (!canManage) {
    return (
      <Text size="sm">
        {source.serverOnly
          ? t(($) => $.settings.eventSources.serverOnly)
          : t(($) => $.settings.eventSources.serverOnlyOff)}
      </Text>
    )
  }

  return (
    <Switch
      label={t(($) => $.settings.eventSources.serverOnly)}
      description={t(($) => $.settings.eventSources.serverOnlyDescription)}
      checked={source.serverOnly}
      disabled={declare.isPending}
      onChange={(event) => {
        if (!event.currentTarget.checked) {
          changeTrust(false)
          return
        }
        confirm({
          title: t(($) => $.settings.eventSources.serverOnlyConfirmTitle),
          name: source.inputName,
          description: t(($) => $.settings.eventSources.serverOnlyConfirmDescription),
          confirmLabel: t(($) => $.settings.eventSources.serverOnlyConfirm),
          typedName: source.keyPrefix === null ? undefined : source.inputName,
          onConfirm: () => changeTrust(true),
        })
      }}
    />
  )
}

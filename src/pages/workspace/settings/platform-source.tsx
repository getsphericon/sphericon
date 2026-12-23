import {
  Alert,
  Box,
  Button,
  Code,
  EmptyState,
  Group,
  Menu,
  Modal,
  Stack,
  Switch,
  Text,
  Title,
} from '@mantine/core'
import { IconEye, IconPencil, IconPlugOff } from '@tabler/icons-react'
import { queryOptions, useSuspenseQueries } from '@tanstack/react-query'
import { Outlet } from '@tanstack/react-router'
import { useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { CopyField } from '../../../components/CopyField.tsx'
import { DataTable } from '../../../components/DataTable.tsx'
import { Icon } from '../../../components/Icon.tsx'
import { AddButtonLink, EmptyAddLink, PageHeader } from '../../../components/PageHeader.tsx'
import { ProviderGuide } from '../../../components/ProviderGuide.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { ResourceActionsMenu } from '../../../components/ResourceActionsMenu.tsx'
import { AnchorLink, MenuItemLink } from '../../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../../components/RowActionsMenu.tsx'
import { RowButton } from '../../../components/RowLink.tsx'
import { PageSkeleton } from '../../../components/Skeletons.tsx'
import { StatusLine } from '../../../components/StatusLine.tsx'
import type {
  SiteEventSourceKeyResponse,
  SiteEventSourcePaths,
  SiteEventSourceResource,
  SiteProviderCatalogEntry,
  SiteWorkspaceResource,
} from '../../../generated/site-orval/models.ts'
import { getSiteAttentionGetSuspenseQueryOptions } from '../../../generated/site-orval/site-attention/site-attention.ts'
import { getSiteConnectionsCatalogSuspenseQueryOptions } from '../../../generated/site-orval/site-connections/site-connections.ts'
import {
  getSiteEventSourcesListSuspenseQueryOptions,
  useSiteEventSourcesCreateKey,
  useSiteEventSourcesRevokeKeys,
  useSiteEventSourcesUpdate,
} from '../../../generated/site-orval/site-event-sources/site-event-sources.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { Route as liveEventsRoute } from '../../../routes/workspaces/$workspaceId/live-events.tsx'
import { Route as dataSourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources.tsx'
import { Route as platformRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform.tsx'
import { Route as newInputRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform/inputs/new.tsx'
import { Route as platformInputRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform_.inputs.$inputId.tsx'
import { dataSourceEntry } from '../../../utils/catalogEntry.ts'
import { dataSourceKind } from '../../../utils/dataSourceLink.ts'
import { can } from '../../../utils/permissions.ts'
import { workspaceOptions } from '../../../utils/workspace.ts'
import { OneTimeSecret } from '../OneTimeSecret.tsx'
import { ApiEventAuthentication } from './ApiEventAuthentication.tsx'
import { ApiEventSample } from './ApiEventSample.tsx'
import { DataSourceLogo } from './DataSourceLogo.tsx'
import {
  EventSourceLifecycleActions,
  RestoreEventSourceInput,
} from './EventSourceLifecycleActions.tsx'
import type { EventSourceInputPath } from './EventSourceLifecycleActions.tsx'
import { EventSourceRotationActions, PreviousKeyMetadata } from './EventSourceRotation.tsx'
import { EventSourceStatus } from './EventSourceStatus.tsx'
import { PlatformInputNameAction } from './PlatformInputNameAction.tsx'
import { PlatformSetup } from './PlatformSetup.tsx'
import { ProviderSetupNotice } from './ProviderSetupNotice.tsx'
import { StoreConnections } from './StoreConnections.tsx'

export function PlatformSourcePage() {
  const { workspaceId, platform } = platformRoute.useParams()
  const { inputId, connectionId } = platformRoute.useSearch()
  return (
    <PlatformPage
      workspaceId={workspaceId}
      platform={platform}
      inputId={inputId}
      connectionId={connectionId}
    />
  )
}

export function PlatformInputPage() {
  const { workspaceId, platform, inputId } = platformInputRoute.useParams()
  return <PlatformPage workspaceId={workspaceId} platform={platform} inputId={inputId} />
}

interface PlatformAddress {
  workspaceId: string
  platform: string
  inputId?: string | undefined
  connectionId?: string | undefined
}

function PlatformPage({ workspaceId, platform, inputId, connectionId }: PlatformAddress) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      key={JSON.stringify([workspaceId, platform])}
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.settings.eventSources.loadError)}
    >
      <PlatformSource
        workspaceId={workspaceId}
        platform={platform}
        inputId={inputId}
        connectionId={connectionId}
      />
    </QueryBoundary>
  )
}

type PlatformProps = Pick<PlatformAddress, 'workspaceId' | 'platform'> & {
  entry: SiteProviderCatalogEntry | undefined
  inputs: SiteEventSourceResource[]
  canManage: boolean
}

function PlatformSource({ workspaceId, platform, inputId, connectionId }: PlatformAddress) {
  const { t } = useTranslation()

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
  const props = {
    workspaceId,
    platform,
    entry,
    inputs,
    canManage: can(workspace, 'event_sources:manage'),
  }
  if (!workspace || (!entry && inputs.length === 0)) {
    return <Alert>{t(($) => $.settings.eventSources.platformNotFound)}</Alert>
  }
  return (
    <PlatformOverview
      {...props}
      workspace={workspace}
      inputId={inputId}
      connectionId={connectionId}
    />
  )
}

function PlatformOverview({
  workspaceId,
  platform,
  entry,
  inputs,
  canManage,
  inputId,
  connectionId,
  workspace,
}: PlatformProps &
  Pick<PlatformAddress, 'inputId' | 'connectionId'> & { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const navigate = platformRoute.useNavigate()
  const available = entry?.eventSourceSetup === 'eventSource'
  const reception = entry?.dataSource?.receiveEvents
  const forwarded = reception?.mode === 'forwarded' || inputs.length > 0
  const guide = entry && dataSourceKind(entry) === 'guide'
  const [issuedKey, setIssuedKey] = useState<SiteEventSourceKeyResponse | null>(null)
  const selected = inputs.find((input) => input.inputId === inputId)
  const showInput = (input?: SiteEventSourceResource) =>
    void navigate({
      to: platformRoute.to,
      params: { workspaceId, platform },
      search: { inputId: input?.inputId },
      replace: input === undefined,
      resetScroll: false,
    })
  const openInput = (input: SiteEventSourceResource) => showInput(input)
  const closeInput = () => showInput()
  const canAdd = canManage && entry?.canAddEventSourceInput === true

  return (
    <Stack>
      <PlatformHeader workspaceId={workspaceId} platform={platform} entry={entry}>
        {canAdd && inputs.some((input) => input.archivedAt === null) && (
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
          onOpen={openInput}
          onKeyChange={setIssuedKey}
        />
      )}
      <PlatformStores
        workspace={workspace}
        platform={platform}
        entry={entry}
        inputId={inputId}
        connectionId={connectionId}
        hasInputs={inputs.length > 0}
      />
      <DataSourceInstructions
        entry={entry}
        workspaceId={workspaceId}
        forwarded={forwarded}
        available={available}
        guide={guide}
      />
      <RotatedKeyModal
        inputs={inputs}
        canManage={canManage}
        issued={issuedKey}
        onClose={() => setIssuedKey(null)}
      />
      <Modal
        opened={inputId !== undefined}
        title={selected?.inputName ?? t(($) => $.settings.eventSources.connectionSettings)}
        onClose={closeInput}
      >
        {selected ? (
          <PlatformInput
            key={selected.inputId}
            workspaceId={workspaceId}
            canManage={canManage}
            source={selected}
            available={available}
            paths={entry?.eventSourcePaths}
          />
        ) : (
          <Alert>{t(($) => $.settings.eventSources.platformNotFound)}</Alert>
        )}
      </Modal>
      <Outlet />
    </Stack>
  )
}

// The store connections of a platform that has accounts of its own.
function PlatformStores({
  workspace,
  platform,
  entry,
  inputId,
  connectionId,
  hasInputs,
}: Pick<PlatformAddress, 'platform' | 'inputId' | 'connectionId'> &
  Pick<PlatformProps, 'entry'> & { workspace: SiteWorkspaceResource; hasInputs: boolean }) {
  const { t } = useTranslation()
  const navigate = platformRoute.useNavigate()
  if (!entry || !hasAccounts(entry, hasInputs, connectionId)) {
    return null
  }
  return (
    <Stack gap="xs">
      <PageHeader order={2} title={t(($) => $.settings.store.connections)} />
      <StoreConnections
        workspace={workspace}
        provider={entry}
        connectionId={inputId === undefined ? connectionId : undefined}
        onSelect={(id) =>
          void navigate({
            to: platformRoute.to,
            params: { workspaceId: workspace.id, platform },
            search: { connectionId: id, page: 1 },
            replace: id === undefined,
            resetScroll: false,
          })
        }
      />
    </Stack>
  )
}

function hasAccounts(
  entry: SiteProviderCatalogEntry,
  hasInputs: boolean,
  connectionId: string | undefined,
) {
  if (dataSourceKind(entry) === 'guide') {
    return false
  }
  const reception = entry.dataSource?.receiveEvents
  return Boolean(
    entry.setupKind === 'oauth' ||
    reception?.mode === 'direct' ||
    entry.dataSource?.importStreams.length ||
    entry.dataSource?.subscriptionTopics.length ||
    connectionId !== undefined,
  )
}

function PlatformInputs({
  workspaceId,
  platform,
  inputs,
  canAdd,
  canManage,
  available,
  onOpen,
  onKeyChange,
}: Pick<PlatformProps, 'workspaceId' | 'platform' | 'inputs' | 'canManage'> & {
  canAdd: boolean
  available: boolean
  onOpen: (input: SiteEventSourceResource) => void
  onKeyChange: (issued: SiteEventSourceKeyResponse) => void
}) {
  const { t } = useTranslation()
  const [showArchived, setShowArchived] = useState(false)
  const active = inputs.filter((input) => input.archivedAt === null)
  const archived = inputs.filter((input) => input.archivedAt !== null)
  return (
    <DataTable
      attributes={{
        table: { 'aria-label': t(($) => $.settings.eventSources.connections) },
      }}
      data={showArchived ? archived : active}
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
      rowClick={{ open: onOpen }}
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
            <RowButton onClick={() => onOpen(original)}>{original.inputName}</RowButton>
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
              onEdit={() => onOpen(original)}
              onKeyChange={onKeyChange}
            />
          ),
        },
      ]}
    />
  )
}

function AddInputLink({
  workspaceId,
  platform,
}: Pick<PlatformAddress, 'workspaceId' | 'platform'>) {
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

// The Key a rotation from a row issued, shown once while it is still the input's current one.
function RotatedKeyModal({
  inputs,
  canManage,
  issued,
  onClose,
}: Pick<PlatformProps, 'inputs' | 'canManage'> & {
  issued: SiteEventSourceKeyResponse | null
  onClose: () => void
}) {
  const rotated = inputs.find((input) => input.inputId === issued?.resource.inputId)
  return (
    <Modal
      opened={
        canManage &&
        rotated !== undefined &&
        issued !== null &&
        rotated.keyPrefix === issued.resource.keyPrefix
      }
      onClose={onClose}
      title={rotated?.inputName}
    >
      {rotated && <CurrentInputSecret source={rotated} issued={issued} />}
    </Modal>
  )
}

function DataSourceInstructions({
  entry,
  workspaceId,
  forwarded,
  available,
  guide,
}: {
  entry: SiteProviderCatalogEntry | undefined
  workspaceId: string
  forwarded: boolean
  available: boolean
  guide: boolean | undefined
}) {
  if (forwarded) {
    return (
      <>
        {!available && <ProviderSetupNotice entry={entry} eventSource />}
        <PlatformSetup entry={entry} />
      </>
    )
  }

  return (
    <>
      <ProviderGuide entry={entry} />
      {guide && (
        <>
          <ApiEventAuthentication workspaceId={workspaceId} />
          <ApiEventSample format="http" />
        </>
      )}
    </>
  )
}

function PlatformInputRowActions({
  path,
  source,
  canManage,
  onEdit,
  onKeyChange,
}: {
  path: EventSourceInputPath
  source: SiteEventSourceResource
  canManage: boolean
  onEdit: () => void
  onKeyChange: (issued: SiteEventSourceKeyResponse) => void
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
      <Menu.Item
        leftSection={canManage ? <Icon icon={IconPencil} /> : <Icon icon={IconEye} />}
        onClick={onEdit}
      >
        {canManage
          ? t(($) => $.actions.edit)
          : t(($) => $.settings.eventSources.connectionSettings)}
      </Menu.Item>
      {canManage && (
        <>
          {source.keyPrefix !== null && !source.previousKey && (
            <EventSourceRotationActions source={source} path={path} onKeyChange={onKeyChange} />
          )}
          <EventSourceLifecycleActions path={path} source={source} />
        </>
      )}
    </RowActionsMenu>
  )
}

function PlatformInput({
  workspaceId,
  canManage,
  source,
  available,
  paths,
}: Pick<PlatformProps, 'workspaceId' | 'canManage'> & {
  source: SiteEventSourceResource
  available: boolean
  paths: SiteEventSourcePaths | undefined
}) {
  const { t } = useTranslation()
  const [issuedKey, setIssuedKey] = useState<SiteEventSourceKeyResponse | null>(null)
  const archived = source.archivedAt !== null
  const path = { workspaceId, inputId: source.inputId }

  return (
    <Stack>
      <StatusLine
        status={
          <EventSourceStatus workspaceId={workspaceId} source={source} available={available} />
        }
      >
        <DeliveryActivity source={source} />
        <AnchorLink
          size="sm"
          to={liveEventsRoute.to}
          params={{ workspaceId }}
          search={{ inputId: source.inputId }}
        >
          {t(($) => $.liveEvents.title)}
        </AnchorLink>
      </StatusLine>
      {canManage && (
        <>
          <Group>
            <PlatformActions path={path} source={source} onKeyChange={setIssuedKey} />
          </Group>
          <CurrentInputSecret source={source} issued={issuedKey} />
        </>
      )}
      {archived && <Alert>{t(($) => $.settings.eventSources.archivedDescription)}</Alert>}
      <InputKeyMetadata source={source} />
      <ServerOnlySwitch
        path={path}
        source={source}
        canManage={canManage && !archived}
        onKeyChange={setIssuedKey}
      />
      {paths && source.enabled && source.keyPrefix && (
        <PlatformInputDiagnostics paths={paths} name={source.inputName} />
      )}
    </Stack>
  )
}

function PlatformInputDiagnostics({ paths, name }: { paths: SiteEventSourcePaths; name: string }) {
  const { t } = useTranslation()
  return (
    <Stack gap="xs">
      <Title order={2}>{t(($) => $.settings.eventSources.testSetup)}</Title>
      <Text size="sm">{t(($) => $.settings.eventSources.inputTestAuthorization, { name })}</Text>
      <Text size="sm">
        <Code>{'Authorization: Bearer <key>'}</Code>
      </Text>
      <CopyField
        label={t(($) => $.settings.eventSources.testAuthenticationUrl)}
        description={t(($) => $.settings.eventSources.testAuthenticationDescription)}
        value={new URL(paths.testAuth, window.location.origin).href}
      />
      <CopyField
        label={t(($) => $.settings.eventSources.testDeliveryUrl)}
        description={t(($) => $.settings.eventSources.testDeliveryDescription)}
        value={new URL(paths.testDelivery, window.location.origin).href}
      />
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
      leftSection={
        <DataSourceLogo
          entry={entry}
          workspaceId={workspaceId}
          kind={(entry && dataSourceKind(entry)) ?? 'adapter'}
        />
      }
    >
      {children}
    </PageHeader>
  )
}

function CurrentInputSecret({
  source,
  issued,
}: {
  source: SiteEventSourceResource | undefined
  issued: SiteEventSourceKeyResponse | null
}) {
  const { t } = useTranslation()
  if (
    !source?.keyPrefix ||
    !issued ||
    source.inputId !== issued.resource.inputId ||
    source.keyPrefix !== issued.resource.keyPrefix
  ) {
    return null
  }
  return <OneTimeSecret title={t(($) => $.settings.eventSources.keyNotice)} value={issued.key} />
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
      {source.enabled && source.keyPrefix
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

function PlatformActions({
  path,
  source,
  onKeyChange,
}: {
  path: EventSourceInputPath
  source: SiteEventSourceResource
  onKeyChange: (issued: SiteEventSourceKeyResponse | null) => void
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const confirm = useConfirmation()
  const reissue = useSiteEventSourcesCreateKey({
    mutation: {
      onSuccess: onKeyChange,
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.eventSources.issueError),
        ),
    },
  })
  const revoke = useSiteEventSourcesRevokeKeys({
    mutation: {
      onSuccess: () => onKeyChange(null),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.eventSources.disconnectError),
        ),
    },
  })

  if (source.archivedAt !== null) {
    return <RestoreEventSourceInput path={path} />
  }
  return (
    <>
      <PlatformInputNameAction path={path} source={source} />
      {source.keyPrefix === null && (
        <Button
          loading={reissue.isPending}
          onClick={() => reissue.mutate({ workspaceId: path.workspaceId, inputId: path.inputId })}
        >
          {t(($) => $.settings.eventSources.issueNewKey)}
        </Button>
      )}
      <ResourceActionsMenu label={t(($) => $.settings.eventSources.actions)}>
        {source.keyPrefix !== null && (
          <EventSourceRotationActions source={source} path={path} onKeyChange={onKeyChange} />
        )}
        {source.keyPrefix !== null && (
          <Menu.Item
            leftSection={<Icon icon={IconPlugOff} />}
            disabled={revoke.isPending}
            onClick={() =>
              confirm({
                title: t(($) => $.settings.eventSources.disconnectConfirmTitle),
                description: t(($) => $.settings.eventSources.disconnectConfirmDescription),
                confirmLabel: t(($) => $.settings.eventSources.revokeAccess),
                typedName: source.inputName,
                onConfirm: () =>
                  revoke.mutate({ workspaceId: path.workspaceId, inputId: path.inputId }),
              })
            }
          >
            {t(($) => $.settings.eventSources.revokeAccess)}
          </Menu.Item>
        )}
        <EventSourceLifecycleActions
          path={path}
          source={source}
          onArchive={() => onKeyChange(null)}
        />
      </ResourceActionsMenu>
    </>
  )
}

function ServerOnlySwitch({
  path,
  source,
  canManage,
  onKeyChange,
}: {
  path: EventSourceInputPath
  source: SiteEventSourceResource
  canManage: boolean
  onKeyChange: (issued: SiteEventSourceKeyResponse | null) => void
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const confirm = useConfirmation()
  const declare = useSiteEventSourcesUpdate({
    mutation: {
      onSuccess: (data) => {
        if (data.key) {
          onKeyChange({ key: data.key, resource: data.resource })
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
          description: t(($) => $.settings.eventSources.serverOnlyConfirmDescription),
          confirmLabel: t(($) => $.settings.eventSources.serverOnlyConfirm),
          typedName: source.keyPrefix === null ? undefined : source.inputName,
          onConfirm: () => changeTrust(true),
        })
      }}
    />
  )
}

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
import { useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { CopyField } from '../../../components/CopyField.tsx'
import { DataTable } from '../../../components/DataTable.tsx'
import { PageHeader } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { ResourceActionsMenu } from '../../../components/ResourceActionsMenu.tsx'
import { useResourceKind } from '../../../components/resourceKind.tsx'
import { AnchorLink, MenuItemLink } from '../../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../../components/RowActionsMenu.tsx'
import { RowButton } from '../../../components/RowLink.tsx'
import { PageSkeleton } from '../../../components/Skeletons.tsx'
import { StatusLine } from '../../../components/StatusLine.tsx'
import {
  siteAttentionGetOptions,
  siteConnectionsCatalogOptions,
  siteEventSourcesIssueKeyMutation,
  siteEventSourcesListOptions,
  siteEventSourcesReissueKeyMutation,
  siteEventSourcesRevokeKeyMutation,
  siteEventSourcesUpdateMutation,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type {
  SiteEventSourceKeyResponse,
  SiteEventSourcePaths,
  SiteEventSourceResource,
  SiteProviderCatalogEntry,
  SiteWorkspaceResource,
} from '../../../generated/site/types.gen.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'
import { Route as liveEventsRoute } from '../../../routes/workspaces/$workspaceId/live-events.tsx'
import { Route as platformRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/platforms/$platform.tsx'
import { Route as platformInputRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/platforms/$platform_.$inputId.tsx'
import { can } from '../../../utils/permissions.ts'
import { isStoreProvider } from '../../../utils/storeProvider.ts'
import { workspaceOptions } from '../../../utils/workspace.ts'
import { OneTimeSecret } from '../OneTimeSecret.tsx'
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
import { AddStoreConnection, StoreConnections } from './StoreConnections.tsx'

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
  const path = { workspaceId }
  const [{ data: workspace }, { data: catalog }, { data: sources }] = useSuspenseQueries({
    queries: [
      workspaceOptions(workspaceId),
      siteConnectionsCatalogOptions({ path }),
      queryOptions({
        ...siteEventSourcesListOptions({ path }),
        refetchInterval: (query) =>
          query.state.data?.some((source) => source.platform === platform && source.previousKey)
            ? 60_000
            : false,
      }),
    ],
  })
  const entry = catalog.find(
    ({ providerId, capabilities }) =>
      providerId === platform && capabilities.includes('eventSource'),
  )
  const inputs = sources.filter((candidate) => candidate.platform === platform)
  const props = {
    workspaceId,
    platform,
    entry,
    inputs,
    canManage: can(workspace, 'event_sources:manage'),
  }
  if (!entry && inputs.length === 0) {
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
  const [issuedKey, setIssuedKey] = useState<SiteEventSourceKeyResponse | null>(null)
  const available = entry?.eventSourceAvailable === true
  const active = inputs.filter((input) => input.archivedAt === null)
  const archived = inputs.filter((input) => input.archivedAt !== null)
  const selected = inputs.find((input) => input.inputId === inputId)
  const connected = inputs.find((input) => input.inputId === issuedKey?.resource.inputId)
  const showInput = (input?: SiteEventSourceResource) =>
    void navigate({
      to: platformRoute.to,
      params: { workspaceId, platform },
      search: { inputId: input?.inputId },
      replace: input === undefined,
      resetScroll: false,
    })
  const openInput = (input: SiteEventSourceResource) => {
    setIssuedKey(null)
    showInput(input)
  }
  const closeInput = () => showInput()

  return (
    <Stack>
      <PlatformHeader workspaceId={workspaceId} platform={platform} entry={entry}>
        {canManage &&
          (inputs.length === 0 ? (
            <ConnectPlatform
              workspaceId={workspaceId}
              platform={platform}
              available={available}
              onKeyChange={setIssuedKey}
            />
          ) : (
            <PlatformInputNameAction workspaceId={workspaceId} platform={platform} />
          ))}
      </PlatformHeader>
      <DataTable
        striped
        attributes={{ table: { 'aria-label': t(($) => $.settings.eventSources.connections) } }}
        data={active}
        getRowId={(input) => input.inputId}
        rowClick={{ open: openInput }}
        search={false}
        refreshQueryKey={siteEventSourcesListOptions({ path: { workspaceId } }).queryKey}
        refreshAlsoQueryKeys={[
          siteConnectionsCatalogOptions({ path: { workspaceId } }).queryKey,
          siteAttentionGetOptions({ path: { workspaceId } }).queryKey,
        ]}
        emptyState={<EmptyState title={t(($) => $.settings.eventSources.noConnections)} />}
        columns={[
          {
            accessorKey: 'inputName',
            header: t(($) => $.settings.eventSources.inputName),
            cell: ({ row: { original } }) => (
              <RowButton onClick={() => openInput(original)}>{original.inputName}</RowButton>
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
                path={{ workspaceId, platform, inputId: original.inputId }}
                source={original}
                canManage={canManage}
                onEdit={() => openInput(original)}
              />
            ),
          },
        ]}
      />
      {archived.length > 0 && (
        <Stack gap="xs">
          <Text size="sm" fw={600}>
            {t(($) => $.settings.eventSources.archivedInputs)}
          </Text>
          <Group>
            {archived.map((input) => (
              <RowButton key={input.inputId} onClick={() => openInput(input)}>
                {input.inputName}
              </RowButton>
            ))}
          </Group>
        </Stack>
      )}
      {entry && isStoreProvider(entry) && (
        <Stack gap="xs">
          <PageHeader order={2} title={t(($) => $.settings.store.connections)}>
            <AddStoreConnection
              workspaceId={workspaceId}
              provider={entry}
              label={t(($) => $.settings.store.addConnection)}
            />
          </PageHeader>
          <StoreConnections
            workspace={workspace}
            provider={entry}
            connectionId={inputId === undefined ? connectionId : undefined}
            onSelect={(id) =>
              void navigate({
                to: platformRoute.to,
                params: { workspaceId, platform },
                search: { connectionId: id },
                replace: id === undefined,
                resetScroll: false,
              })
            }
          />
        </Stack>
      )}
      {!available && <ProviderSetupNotice entry={entry} eventSource />}
      {canManage && <CurrentInputSecret source={connected} issued={issuedKey} />}
      <PlatformSetup entry={entry} />
      <Modal
        opened={inputId !== undefined}
        title={selected?.inputName ?? t(($) => $.settings.eventSources.connectionSettings)}
        onClose={closeInput}
      >
        {selected ? (
          <PlatformInput
            key={selected.inputId}
            workspaceId={workspaceId}
            platform={platform}
            canManage={canManage}
            source={selected}
            available={available}
            paths={entry?.eventSourcePaths}
          />
        ) : (
          <Alert>{t(($) => $.settings.eventSources.platformNotFound)}</Alert>
        )}
      </Modal>
    </Stack>
  )
}

function PlatformInputRowActions({
  path,
  source,
  canManage,
  onEdit,
}: {
  path: EventSourceInputPath
  source: SiteEventSourceResource
  canManage: boolean
  onEdit: () => void
}) {
  const { t } = useTranslation()
  const [issuedKey, setIssuedKey] = useState<SiteEventSourceKeyResponse | null>(null)
  return (
    <>
      <RowActionsMenu>
        <MenuItemLink
          leftSection={<IconEye size={16} />}
          to={liveEventsRoute.to}
          params={{ workspaceId: path.workspaceId }}
          search={{ inputId: path.inputId }}
        >
          {t(($) => $.liveEvents.title)}
        </MenuItemLink>
        <Menu.Item
          leftSection={canManage ? <IconPencil size={16} /> : <IconEye size={16} />}
          onClick={onEdit}
        >
          {canManage
            ? t(($) => $.actions.edit)
            : t(($) => $.settings.eventSources.connectionSettings)}
        </Menu.Item>
        {canManage && (
          <>
            {source.keyPrefix !== null && !source.previousKey && (
              <EventSourceRotationActions source={source} path={path} onKeyChange={setIssuedKey} />
            )}
            <EventSourceLifecycleActions path={path} source={source} />
          </>
        )}
      </RowActionsMenu>
      <Modal
        opened={
          canManage && issuedKey !== null && source.keyPrefix === issuedKey.resource.keyPrefix
        }
        onClose={() => setIssuedKey(null)}
        title={source.inputName}
      >
        <CurrentInputSecret source={source} issued={issuedKey} />
      </Modal>
    </>
  )
}

function PlatformInput({
  workspaceId,
  platform,
  canManage,
  source,
  available,
  paths,
}: Pick<PlatformProps, 'workspaceId' | 'platform' | 'canManage'> & {
  source: SiteEventSourceResource
  available: boolean
  paths: SiteEventSourcePaths | undefined
}) {
  const { t } = useTranslation()
  const [issuedKey, setIssuedKey] = useState<SiteEventSourceKeyResponse | null>(null)
  const archived = source.archivedAt !== null
  const path = { workspaceId, platform, inputId: source.inputId }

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
      <Title order={2} size="h4">
        {t(($) => $.settings.eventSources.testSetup)}
      </Title>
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
  const kind = useResourceKind('dataSource')
  return (
    <PageHeader
      title={entry?.displayName ?? platform}
      kind={kind}
      leftSection={<DataSourceLogo entry={entry} workspaceId={workspaceId} kind="platform" />}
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

function ConnectPlatform({
  workspaceId,
  platform,
  available,
  onKeyChange,
}: Omit<PlatformAddress, 'inputId'> & {
  available: boolean
  onKeyChange: (issued: SiteEventSourceKeyResponse) => void
}) {
  const { t } = useTranslation()
  const issue = useResourceMutation({
    mutation: siteEventSourcesIssueKeyMutation(),
    errorTitle: t(($) => $.settings.eventSources.issueError),
    onDone: onKeyChange,
  })
  return (
    <Button
      loading={issue.isPending}
      disabled={!available}
      onClick={() => issue.mutate({ path: { workspaceId, platform } })}
    >
      {t(($) => $.settings.eventSources.addConnection)}
    </Button>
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
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const reissue = useResourceMutation({
    mutation: siteEventSourcesReissueKeyMutation(),
    errorTitle: t(($) => $.settings.eventSources.issueError),
    onDone: onKeyChange,
  })
  const revoke = useResourceMutation({
    mutation: siteEventSourcesRevokeKeyMutation(),
    errorTitle: t(($) => $.settings.eventSources.disconnectError),
    onDone: () => onKeyChange(null),
  })

  if (source.archivedAt !== null) {
    return <RestoreEventSourceInput path={path} />
  }
  return (
    <>
      <PlatformInputNameAction
        workspaceId={path.workspaceId}
        platform={path.platform}
        source={source}
      />
      {source.keyPrefix === null && (
        <Button loading={reissue.isPending} onClick={() => reissue.mutate({ path })}>
          {t(($) => $.settings.eventSources.issueNewKey)}
        </Button>
      )}
      <ResourceActionsMenu label={t(($) => $.settings.eventSources.actions)}>
        {source.keyPrefix !== null && (
          <EventSourceRotationActions source={source} path={path} onKeyChange={onKeyChange} />
        )}
        {source.keyPrefix !== null && (
          <Menu.Item
            leftSection={<IconPlugOff size={16} />}
            disabled={revoke.isPending}
            onClick={() =>
              confirm({
                title: t(($) => $.settings.eventSources.disconnectConfirmTitle),
                description: t(($) => $.settings.eventSources.disconnectConfirmDescription),
                confirmLabel: t(($) => $.settings.eventSources.revokeAccess),
                typedName: source.inputName,
                onConfirm: () => revoke.mutate({ path }),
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
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const declare = useResourceMutation({
    mutation: siteEventSourcesUpdateMutation(),
    errorTitle: t(($) => $.settings.eventSources.serverOnlyError),
    onDone: (data) => {
      if (data.key) {
        onKeyChange({ key: data.key, resource: data.resource })
      }
    },
  })
  const changeTrust = (serverOnly: boolean) =>
    declare.mutate({
      path,
      body: { serverOnly },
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

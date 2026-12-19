import { Alert, Button, Group, Menu, Stack, Switch, Text } from '@mantine/core'
import { IconPlugOff } from '@tabler/icons-react'
import { queryOptions, useSuspenseQueries } from '@tanstack/react-query'
import { useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { ResourceActionsMenu } from '../../../components/ResourceActionsMenu.tsx'
import { useResourceKind } from '../../../components/resourceKind.tsx'
import { AnchorLink, ButtonLink } from '../../../components/RouterLink.tsx'
import { PageSkeleton } from '../../../components/Skeletons.tsx'
import { StatusLine } from '../../../components/StatusLine.tsx'
import {
  siteConnectionsCatalogOptions,
  siteEventSourcesIssueKeyMutation,
  siteEventSourcesListOptions,
  siteEventSourcesReissueKeyMutation,
  siteEventSourcesRevokeKeyMutation,
  siteEventSourcesUpdateMutation,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type {
  SiteEventSourceKeyResponse,
  SiteEventSourceResource,
  SiteProviderCatalogEntry,
} from '../../../generated/site/types.gen.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'
import { Route as liveEventsRoute } from '../../../routes/workspaces/$workspaceId/live-events.tsx'
import { Route as platformRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/platforms/$platform.tsx'
import { Route as platformInputRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/platforms/$platform_.$inputId.tsx'
import { can } from '../../../utils/permissions.ts'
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

export function PlatformSourcePage() {
  const { workspaceId, platform } = platformRoute.useParams()
  return <PlatformPage workspaceId={workspaceId} platform={platform} />
}

export function PlatformInputPage() {
  const { workspaceId, platform, inputId } = platformInputRoute.useParams()
  return <PlatformPage workspaceId={workspaceId} platform={platform} inputId={inputId} />
}

interface PlatformAddress {
  workspaceId: string
  platform: string
  inputId?: string | undefined
}

function PlatformPage({ workspaceId, platform, inputId }: PlatformAddress) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      key={JSON.stringify([workspaceId, platform, inputId])}
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.settings.eventSources.loadError)}
    >
      <PlatformSource workspaceId={workspaceId} platform={platform} inputId={inputId} />
    </QueryBoundary>
  )
}

type PlatformProps = Omit<PlatformAddress, 'inputId'> & {
  entry: SiteProviderCatalogEntry | undefined
  inputs: SiteEventSourceResource[]
  canManage: boolean
}

function PlatformSource({ workspaceId, platform, inputId }: PlatformAddress) {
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
  if (inputId === undefined && (entry || inputs.length > 0)) {
    return <PlatformOverview {...props} />
  }
  const source = inputs.find((candidate) => candidate.inputId === inputId)
  if (source) {
    return <PlatformInput {...props} source={source} />
  }
  return <Alert>{t(($) => $.settings.eventSources.platformNotFound)}</Alert>
}

function PlatformOverview({ workspaceId, platform, entry, inputs, canManage }: PlatformProps) {
  const { t } = useTranslation()
  const [issuedKey, setIssuedKey] = useState<SiteEventSourceKeyResponse | null>(null)
  const connecting = inputs.length === 0
  const available = entry?.eventSourceAvailable === true
  // The first connection keeps its just-issued Key on this page until the Member leaves it.
  const connected = inputs.find((candidate) => candidate.inputId === issuedKey?.resource.inputId)

  return (
    <Stack>
      <PlatformHeader workspaceId={workspaceId} platform={platform} entry={entry}>
        {canManage &&
          (connecting ? (
            <ConnectPlatform
              workspaceId={workspaceId}
              platform={platform}
              name={entry?.displayName ?? platform}
              available={available}
              onKeyChange={setIssuedKey}
            />
          ) : (
            <PlatformInputNameAction workspaceId={workspaceId} platform={platform} />
          ))}
      </PlatformHeader>
      {!connecting && (
        <PlatformInputSelector inputs={inputs} platform={platform} workspaceId={workspaceId} />
      )}
      {!available && <Alert>{t(($) => $.settings.eventSources.executorUnavailable)}</Alert>}
      {(connecting || connected) && (
        <>
          <PlatformStatus workspaceId={workspaceId} source={connected} available={available} />
          <CurrentInputSecret source={connected} issued={issuedKey} />
          <PlatformSetup entry={entry} keyPrefix={connected?.keyPrefix ?? null} />
        </>
      )}
    </Stack>
  )
}

function PlatformInput({
  workspaceId,
  platform,
  entry,
  inputs,
  canManage,
  source,
}: PlatformProps & { source: SiteEventSourceResource }) {
  const { t } = useTranslation()
  const [issuedKey, setIssuedKey] = useState<SiteEventSourceKeyResponse | null>(null)
  const available = entry?.eventSourceAvailable === true
  const archived = source.archivedAt !== null
  const path = { workspaceId, platform, inputId: source.inputId }

  return (
    <Stack>
      <PlatformHeader workspaceId={workspaceId} platform={platform} entry={entry}>
        {canManage && (
          <Button.Group>
            <PlatformInputNameAction workspaceId={workspaceId} platform={platform} />
            <PlatformActions path={path} source={source} onKeyChange={setIssuedKey} />
          </Button.Group>
        )}
      </PlatformHeader>
      <PlatformInputSelector inputs={inputs} {...path} />
      <PlatformStatus workspaceId={workspaceId} source={source} available={available} />
      {!archived && !available && (
        <Alert>{t(($) => $.settings.eventSources.executorUnavailable)}</Alert>
      )}
      <CurrentInputSecret source={source} issued={issuedKey} />
      {archived ? (
        <Alert>{t(($) => $.settings.eventSources.archivedDescription)}</Alert>
      ) : (
        <PlatformSetup entry={entry} keyPrefix={source.keyPrefix} />
      )}
      <InputKeyMetadata source={source} />
      <ServerOnlySwitch
        path={path}
        source={source}
        canManage={canManage && !archived}
        onKeyChange={setIssuedKey}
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

function PlatformStatus({
  workspaceId,
  source,
  available,
}: {
  workspaceId: string
  source: SiteEventSourceResource | undefined
  available: boolean
}) {
  return (
    <StatusLine
      status={<EventSourceStatus workspaceId={workspaceId} source={source} available={available} />}
    >
      <DeliveryActivity source={source} workspaceId={workspaceId} />
    </StatusLine>
  )
}

function PlatformInputSelector({
  inputs,
  inputId,
  platform,
  workspaceId,
}: {
  inputs: SiteEventSourceResource[]
} & PlatformAddress) {
  const { t } = useTranslation()
  const activeInputs = inputs.filter((input) => input.archivedAt === null)
  const archivedInputs = inputs.filter((input) => input.archivedAt !== null)
  const inputLink = (input: SiteEventSourceResource) => (
    <ButtonLink
      key={input.inputId}
      to={platformInputRoute.to}
      params={{ workspaceId, platform, inputId: input.inputId }}
      aria-current={input.inputId === inputId ? 'page' : undefined}
      variant={input.inputId === inputId ? 'filled' : 'subtle'}
    >
      {input.inputName}
    </ButtonLink>
  )

  return (
    <Stack gap="xs">
      <Group>{activeInputs.map((input) => inputLink(input))}</Group>
      {archivedInputs.length > 0 && (
        <Stack gap="xs">
          <Text size="sm" fw={600}>
            {t(($) => $.settings.eventSources.archivedInputs)}
          </Text>
          <Group>{archivedInputs.map((input) => inputLink(input))}</Group>
        </Stack>
      )}
    </Stack>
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

function DeliveryActivity({
  source,
  workspaceId,
}: {
  source: SiteEventSourceResource | undefined
  workspaceId: string
}) {
  const { t } = useTranslation()
  let activity = <>{t(($) => $.settings.eventSources.neverDelivered)}</>
  if (source?.lastDeliveredAt) {
    activity = (
      <>
        {t(($) => $.settings.eventSources.lastDelivered)}{' '}
        <RelativeTime value={source.lastDeliveredAt} />
      </>
    )
  } else if (source?.enabled && source.keyPrefix) {
    activity = <>{t(($) => $.settings.eventSources.waitingForEvents)}</>
  }

  return (
    <>
      <Text size="sm">{activity}</Text>
      {source && (
        <AnchorLink
          size="sm"
          to={liveEventsRoute.to}
          params={{ workspaceId }}
          search={{ inputId: source.inputId }}
        >
          {t(($) => $.liveEvents.title)}
        </AnchorLink>
      )}
    </>
  )
}

function InputKeyMetadata({ source }: { source: SiteEventSourceResource }) {
  return (
    <>
      {source.keyPrefix && <KeyMetadata source={source} />}
      {source.previousKey && (
        <PreviousKeyMetadata key={source.previousKey.prefix} previousKey={source.previousKey} />
      )}
    </>
  )
}

function KeyMetadata({ source }: { source: SiteEventSourceResource }) {
  const { t } = useTranslation()
  return (
    <Stack gap="xs">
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
  name,
  available,
  onKeyChange,
}: Omit<PlatformAddress, 'inputId'> & {
  name: string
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
      {t(($) => $.settings.eventSources.connectPlatform, { platform: name })}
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

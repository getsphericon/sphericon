import { Alert, Button, Group, Menu, Stack, Switch, Text } from '@mantine/core'
import { IconPlugOff } from '@tabler/icons-react'
import { useSuspenseQueries, useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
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

// PlatformSourcePage is where an Owner or Admin connects a customer data platform (ADR 0236): it
// issues the Key that connects it (or revokes it), and shows the URL to paste and the Key once.
export function PlatformSourcePage() {
  const { t } = useTranslation()
  const { workspaceId, platform } = platformRoute.useParams()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.settings.eventSources.loadError)}
    >
      {/* By platform, so a Key just issued never shows on another platform's page. */}
      <PlatformSource key={`${workspaceId}/${platform}`} />
    </QueryBoundary>
  )
}

function PlatformSource() {
  const { workspaceId, platform } = platformRoute.useParams()
  const { inputId } = platformRoute.useSearch()
  const [{ data: workspace }, { data: catalog }] = useSuspenseQueries({
    queries: [
      workspaceOptions(workspaceId),
      siteConnectionsCatalogOptions({ path: { workspaceId } }),
    ],
  })
  const entry = catalog.find(
    ({ providerId, capabilities }) =>
      providerId === platform && capabilities.includes('eventSource'),
  )

  return (
    <PlatformInput
      key={inputId ?? ''}
      selectedInputId={inputId}
      workspaceId={workspaceId}
      platform={platform}
      entry={entry}
      canManage={can(workspace, 'event_sources:manage')}
    />
  )
}

function PlatformInput({
  selectedInputId,
  workspaceId,
  platform,
  entry,
  canManage,
}: {
  selectedInputId: string | undefined
  workspaceId: string
  platform: string
  entry: SiteProviderCatalogEntry | undefined
  canManage: boolean
}) {
  const { t } = useTranslation()
  const kind = useResourceKind('dataSource')
  const { data: sources } = useSuspenseQuery({
    ...siteEventSourcesListOptions({ path: { workspaceId } }),
    refetchInterval: (query) =>
      query.state.data?.some((source) => source.platform === platform && source.previousKey)
        ? 60_000
        : false,
  })
  // A Key just issued, shown once: the page keeps it only while it stays mounted, so a reload does
  // not bring it back.
  const [issuedKey, setIssuedKey] = useState<SiteEventSourceKeyResponse | null>(null)
  const inputs = sources.filter((candidate) => candidate.platform === platform)
  const source = selectPlatformInput(inputs, selectedInputId)
  const name = entry?.displayName ?? platform
  const available = entry?.eventSourceAvailable === true
  // An Event source without a Key is disconnected: it stays for its Visitors and its declaration.
  const keyPrefix = source?.keyPrefix ?? null
  const inputPath = source && { workspaceId, platform, inputId: source.inputId }
  const archived = source !== undefined && source.archivedAt !== null

  if (!entry && !source) {
    return <Alert>{t(($) => $.settings.eventSources.platformNotFound)}</Alert>
  }
  return (
    <Stack>
      <PageHeader
        title={name}
        kind={kind}
        leftSection={<DataSourceLogo entry={entry} workspaceId={workspaceId} kind="platform" />}
      >
        {canManage && (
          <PlatformActions
            workspaceId={workspaceId}
            platform={platform}
            inputPath={inputPath}
            name={name}
            source={source}
            available={available}
            onKeyChange={setIssuedKey}
          />
        )}
      </PageHeader>
      {source && (
        <PlatformInputSelector inputs={inputs} source={source} workspaceId={workspaceId} />
      )}
      <StatusLine
        status={
          <EventSourceStatus workspaceId={workspaceId} source={source} available={available} />
        }
      >
        <DeliveryActivity source={source} workspaceId={workspaceId} />
      </StatusLine>
      {!archived && !available && (
        <Alert>{t(($) => $.settings.eventSources.executorUnavailable)}</Alert>
      )}
      <CurrentInputSecret source={source} issued={issuedKey} />
      {archived ? (
        <Alert>{t(($) => $.settings.eventSources.archivedDescription)}</Alert>
      ) : (
        <PlatformSetup entry={entry} keyPrefix={keyPrefix} />
      )}
      {source && <InputKeyMetadata source={source} />}
      {source && inputPath && (
        <ServerOnlySwitch
          path={inputPath}
          source={source}
          canManage={canManage && !archived}
          onKeyChange={setIssuedKey}
        />
      )}
    </Stack>
  )
}

function selectPlatformInput(
  inputs: SiteEventSourceResource[],
  selectedInputId: string | undefined,
) {
  return (
    inputs.find((input) => input.inputId === selectedInputId) ??
    inputs.find((input) => input.archivedAt === null) ??
    inputs[0]
  )
}

function PlatformInputSelector({
  inputs,
  source,
  workspaceId,
}: {
  inputs: SiteEventSourceResource[]
  source: SiteEventSourceResource
  workspaceId: string
}) {
  const { t } = useTranslation()
  const { platform } = source
  const activeInputs = inputs.filter((input) => input.archivedAt === null)
  const archivedInputs = inputs.filter((input) => input.archivedAt !== null)
  const inputLink = (input: SiteEventSourceResource) => (
    <ButtonLink
      key={input.inputId}
      to={platformRoute.to}
      params={{ workspaceId, platform }}
      search={{ inputId: input.inputId }}
      aria-current={input.inputId === source.inputId ? 'page' : undefined}
      variant={input.inputId === source.inputId ? 'filled' : 'subtle'}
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

// First connect and restoring access each issue a Key once.
function PlatformActions({
  workspaceId,
  platform,
  inputPath,
  name,
  source,
  available,
  onKeyChange,
}: {
  workspaceId: string
  platform: string
  inputPath: EventSourceInputPath | undefined
  name: string
  source: SiteEventSourceResource | undefined
  available: boolean
  onKeyChange: (issued: SiteEventSourceKeyResponse | null) => void
}) {
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const path = { workspaceId, platform }
  const issue = useResourceMutation({
    mutation: siteEventSourcesIssueKeyMutation(),
    errorTitle: t(($) => $.settings.eventSources.issueError),
    onDone: onKeyChange,
  })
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

  if (source === undefined || inputPath === undefined) {
    return (
      <Button
        loading={issue.isPending}
        disabled={!available}
        onClick={() => issue.mutate({ path })}
      >
        {t(($) => $.settings.eventSources.connectPlatform, { platform: name })}
      </Button>
    )
  }
  const add = <PlatformInputNameAction workspaceId={workspaceId} platform={platform} />
  if (source.archivedAt !== null) {
    return (
      <Group>
        {add}
        <RestoreEventSourceInput path={inputPath} />
      </Group>
    )
  }
  return (
    <Group>
      {add}
      <PlatformInputNameAction workspaceId={workspaceId} platform={platform} source={source} />
      {source.keyPrefix === null && (
        <Button loading={reissue.isPending} onClick={() => reissue.mutate({ path: inputPath })}>
          {t(($) => $.settings.eventSources.issueNewKey)}
        </Button>
      )}
      <ResourceActionsMenu label={t(($) => $.settings.eventSources.actions)}>
        {source.keyPrefix !== null && (
          <EventSourceRotationActions source={source} path={inputPath} onKeyChange={onKeyChange} />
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
                onConfirm: () => revoke.mutate({ path: inputPath }),
              })
            }
          >
            {t(($) => $.settings.eventSources.revokeAccess)}
          </Menu.Item>
        )}
        <EventSourceLifecycleActions
          path={inputPath}
          source={source}
          onArchive={() => onKeyChange(null)}
        />
      </ResourceActionsMenu>
    </Group>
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

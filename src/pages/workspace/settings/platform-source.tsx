import { Alert, Anchor, Button, Menu, Stack, Switch, Text } from '@mantine/core'
import { IconKey, IconPlugOff } from '@tabler/icons-react'
import { useSuspenseQueries, useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { CopyField } from '../../../components/CopyField.tsx'
import { PageHeader } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { ResourceActionsMenu } from '../../../components/ResourceActionsMenu.tsx'
import { useResourceKind } from '../../../components/resourceKind.tsx'
import { PageSkeleton } from '../../../components/Skeletons.tsx'
import { StatusLine } from '../../../components/StatusLine.tsx'
import {
  siteConnectionsCatalogOptions,
  siteEventSourcesIssueKeyMutation,
  siteEventSourcesListOptions,
  siteEventSourcesRevokeKeyMutation,
  siteEventSourcesUpdateMutation,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type {
  SiteEventSourceResource,
  SiteProviderCatalogEntry,
} from '../../../generated/site/types.gen.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'
import { Route as platformRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/platforms/$platform.tsx'
import { can } from '../../../utils/permissions.ts'
import { workspaceOptions } from '../../../utils/workspace.ts'
import { OneTimeSecret } from '../OneTimeSecret.tsx'
import { DataSourceLogo } from './DataSourceLogo.tsx'
import { EventSourceStatus } from './EventSourceStatus.tsx'

// PlatformSourcePage is where an Owner or Admin connects a customer data platform (ADR 0236): it
// issues the Key that connects it (or revokes it), and shows the URL to paste and the Key once.
export function PlatformSourcePage() {
  const { t } = useTranslation()
  const { platform } = platformRoute.useParams()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.settings.eventSources.loadError)}
    >
      {/* By platform, so a Key just issued never shows on another platform's page. */}
      <PlatformSource key={platform} />
    </QueryBoundary>
  )
}

function PlatformSource() {
  const { workspaceId, platform } = platformRoute.useParams()
  const { t } = useTranslation()
  const kind = useResourceKind('dataSource')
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

  // The API refuses the Event sources to anyone who may not manage them.
  if (!can(workspace, 'event_sources:manage')) {
    return (
      <Stack>
        <PageHeader
          title={entry?.displayName ?? platform}
          kind={kind}
          leftSection={<DataSourceLogo entry={entry} workspaceId={workspaceId} kind="platform" />}
        />
        <Alert>{t(($) => $.settings.eventSources.manageRequired)}</Alert>
      </Stack>
    )
  }
  return <ManagedPlatform workspaceId={workspaceId} platform={platform} entry={entry} />
}

function ManagedPlatform({
  workspaceId,
  platform,
  entry,
}: {
  workspaceId: string
  platform: string
  entry: SiteProviderCatalogEntry | undefined
}) {
  const { t } = useTranslation()
  const kind = useResourceKind('dataSource')
  const { data: sources } = useSuspenseQuery(siteEventSourcesListOptions({ path: { workspaceId } }))
  // A Key just issued, shown once: the page keeps it only while it stays mounted, so a reload does
  // not bring it back.
  const [issuedKey, setIssuedKey] = useState<string | null>(null)
  const source = sources.find((candidate) => candidate.platform === platform)
  const name = entry?.displayName ?? platform
  const available = entry?.eventSourceAvailable === true
  // An Event source without a Key is disconnected: it stays for its Visitors and its declaration.
  const keyPrefix = source?.keyPrefix ?? null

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
        <PlatformActions
          workspaceId={workspaceId}
          platform={platform}
          name={name}
          connected={keyPrefix !== null}
          available={available}
          onKeyChange={setIssuedKey}
        />
      </PageHeader>
      <StatusLine
        status={
          <EventSourceStatus workspaceId={workspaceId} source={source} available={available} />
        }
      >
        <Text size="sm">
          {source && source.lastDeliveredAt !== null ? (
            <>
              {t(($) => $.settings.eventSources.lastDelivered)}{' '}
              <RelativeTime value={source.lastDeliveredAt} />
            </>
          ) : (
            t(($) => $.settings.eventSources.neverDelivered)
          )}
        </Text>
      </StatusLine>
      {!available && <Alert>{t(($) => $.settings.eventSources.executorUnavailable)}</Alert>}
      {keyPrefix !== null && issuedKey !== null && (
        <OneTimeSecret title={t(($) => $.settings.eventSources.keyNotice)} value={issuedKey} />
      )}
      <Text variant="description">
        {entry?.setupInstructions || t(($) => $.settings.eventSources.description)}
      </Text>
      {entry?.documentationUrl && (
        <Anchor href={entry.documentationUrl} target="_blank" rel="noreferrer" size="sm">
          {t(($) => $.settings.eventSources.setupGuide, { platform: name })}
        </Anchor>
      )}
      {keyPrefix !== null && (
        <CopyField
          label={t(($) => $.settings.eventSources.url)}
          description={t(($) => $.settings.eventSources.keyPrefix, { prefix: keyPrefix })}
          // The instance's own address: the console is served from it.
          value={`${window.location.origin}/sources/${platform}`}
        />
      )}
      {source && <ServerOnlySwitch workspaceId={workspaceId} source={source} />}
    </Stack>
  )
}

// What the page does to the connection: Connect while there is none, else a menu, as everything in
// it asks first. Connecting and regenerating are one operation: the Key is issued, and shown once.
function PlatformActions({
  workspaceId,
  platform,
  name,
  connected,
  available,
  onKeyChange,
}: {
  workspaceId: string
  platform: string
  name: string
  connected: boolean
  available: boolean
  onKeyChange: (key: string | null) => void
}) {
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const path = { workspaceId, platform }
  const issue = useResourceMutation({
    mutation: siteEventSourcesIssueKeyMutation(),
    errorTitle: t(($) => $.settings.eventSources.issueError),
    onDone: (data) => onKeyChange(data.key),
  })
  const revoke = useResourceMutation({
    mutation: siteEventSourcesRevokeKeyMutation(),
    errorTitle: t(($) => $.settings.eventSources.disconnectError),
    onDone: () => onKeyChange(null),
  })

  if (!connected) {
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
  return (
    <ResourceActionsMenu label={t(($) => $.settings.eventSources.actions)}>
      <Menu.Item
        leftSection={<IconKey size={16} />}
        disabled={issue.isPending}
        onClick={() =>
          confirm({
            title: t(($) => $.settings.eventSources.regenerateConfirmTitle, { platform: name }),
            description: t(($) => $.settings.eventSources.regenerateConfirmDescription),
            confirmLabel: t(($) => $.settings.eventSources.regenerate),
            onConfirm: () => issue.mutate({ path }),
          })
        }
      >
        {t(($) => $.settings.eventSources.regenerate)}
      </Menu.Item>
      <Menu.Divider />
      <Menu.Item
        leftSection={<IconPlugOff size={16} />}
        disabled={revoke.isPending}
        onClick={() =>
          confirm({
            title: t(($) => $.settings.eventSources.disconnectConfirmTitle, { platform: name }),
            description: t(($) => $.settings.eventSources.disconnectConfirmDescription),
            confirmLabel: t(($) => $.settings.eventSources.disconnect),
            onConfirm: () => revoke.mutate({ path }),
          })
        }
      >
        {t(($) => $.settings.eventSources.disconnect)}
      </Menu.Item>
    </ResourceActionsMenu>
  )
}

function ServerOnlySwitch({
  workspaceId,
  source,
}: {
  workspaceId: string
  source: SiteEventSourceResource
}) {
  const { t } = useTranslation()
  const declare = useResourceMutation({
    mutation: siteEventSourcesUpdateMutation(),
    errorTitle: t(($) => $.settings.eventSources.serverOnlyError),
  })
  return (
    <Switch
      label={t(($) => $.settings.eventSources.serverOnly)}
      description={t(($) => $.settings.eventSources.serverOnlyDescription)}
      checked={source.serverOnly}
      disabled={declare.isPending}
      onChange={(event) =>
        declare.mutate({
          path: { workspaceId, platform: source.platform },
          body: { serverOnly: event.currentTarget.checked },
        })
      }
    />
  )
}

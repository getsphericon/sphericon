import { Anchor, Badge, Box, Button, Group, Paper, Stack, Switch, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { CopyField } from '../../../components/CopyField.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { TableSkeleton } from '../../../components/Skeletons.tsx'
import {
  siteConnectionsCatalogOptions,
  siteEventSourcesIssueKeyMutation,
  siteEventSourcesListOptions,
  siteEventSourcesRevokeKeyMutation,
  siteEventSourcesUpdateMutation,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type {
  SiteProviderCatalogEntry,
  SiteEventSourceResource,
} from '../../../generated/site/types.gen.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'
import { OneTimeSecret } from '../OneTimeSecret.tsx'
import { ProviderLogo } from './ProviderLogo.tsx'

// A Key just issued, shown once: the section keeps it only while it stays mounted, so a reload
// does not bring it back.
interface IssuedKey {
  platform: string
  key: string
}

function EventSourceStatus({ connected, available }: { connected: boolean; available: boolean }) {
  const { t } = useTranslation()
  if (!connected) {
    return (
      <Badge variant="light" color="gray">
        {t(($) => $.settings.eventSources.notConnected)}
      </Badge>
    )
  }
  return (
    <Badge variant="light" color={available ? 'teal' : 'yellow'}>
      {available
        ? t(($) => $.settings.eventSources.connected)
        : t(($) => $.settings.eventSources.unavailable)}
    </Badge>
  )
}

function EventSourceRow({
  workspaceId,
  platform,
  entry,
  source,
  issued,
  onIssued,
}: {
  workspaceId: string
  platform: string
  entry: SiteProviderCatalogEntry | undefined
  source: SiteEventSourceResource | undefined
  issued: IssuedKey | null
  onIssued: (issued: IssuedKey) => void
}) {
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const name = entry?.displayName ?? platform
  // An Event source without a Key is disconnected: it stays for its Visitors and its declaration.
  const keyPrefix = source?.keyPrefix ?? null
  const connected = keyPrefix !== null
  const available = entry?.eventSourceAvailable === true
  // The URL is the instance's own address: the console is served from it.
  const url = `${window.location.origin}/sources/${platform}`

  // Connecting and regenerating are one operation: the Key is issued, and shown once.
  const issue = useResourceMutation({
    mutation: siteEventSourcesIssueKeyMutation(),
    errorTitle: t(($) => $.settings.eventSources.issueError),
    onDone: (data) => onIssued({ platform, key: data.key }),
  })
  const revoke = useResourceMutation({
    mutation: siteEventSourcesRevokeKeyMutation(),
    errorTitle: t(($) => $.settings.eventSources.disconnectError),
  })
  const declare = useResourceMutation({
    mutation: siteEventSourcesUpdateMutation(),
    errorTitle: t(($) => $.settings.eventSources.serverOnlyError),
  })

  const onRegenerate = () =>
    confirm({
      title: t(($) => $.settings.eventSources.regenerateConfirmTitle, { platform: name }),
      description: t(($) => $.settings.eventSources.regenerateConfirmDescription),
      confirmLabel: t(($) => $.settings.eventSources.regenerate),
      onConfirm: () => issue.mutate({ path: { workspaceId, platform } }),
    })
  // Disconnecting loses nothing: the Event source and its Visitors stay, and a new Key opens it
  // again, so the confirmation is not red.
  const onDisconnect = () =>
    confirm({
      title: t(($) => $.settings.eventSources.disconnectConfirmTitle, { platform: name }),
      description: t(($) => $.settings.eventSources.disconnectConfirmDescription),
      confirmLabel: t(($) => $.settings.eventSources.disconnect),
      onConfirm: () => revoke.mutate({ path: { workspaceId, platform } }),
    })

  return (
    <Paper withBorder p="md">
      <Stack gap="sm">
        <Group justify="space-between">
          <Stack gap={2}>
            <Group gap="xs">
              <ProviderLogo entry={entry} workspaceId={workspaceId} />
              <Text fw={600}>{name}</Text>
              <EventSourceStatus connected={connected} available={available} />
            </Group>
            {!available && (
              <Text size="sm">{t(($) => $.settings.eventSources.executorUnavailable)}</Text>
            )}
            {entry?.setupInstructions && <Text size="sm">{entry.setupInstructions}</Text>}
            {entry?.documentationUrl && (
              <Anchor href={entry.documentationUrl} target="_blank" rel="noreferrer" size="xs">
                {t(($) => $.settings.eventSources.setupGuide, { platform: name })}
              </Anchor>
            )}
          </Stack>
          {connected ? (
            <Group gap="xs">
              <Button
                variant="default"
                size="compact-sm"
                loading={issue.isPending}
                onClick={onRegenerate}
              >
                {t(($) => $.settings.eventSources.regenerate)}
              </Button>
              <Button variant="default" size="compact-sm" onClick={onDisconnect}>
                {t(($) => $.settings.eventSources.disconnect)}
              </Button>
            </Group>
          ) : (
            <Button
              variant="default"
              size="compact-sm"
              loading={issue.isPending}
              disabled={!available}
              aria-label={t(($) => $.settings.eventSources.connectPlatform, { platform: name })}
              onClick={() => issue.mutate({ path: { workspaceId, platform } })}
            >
              {t(($) => $.settings.eventSources.connect)}
            </Button>
          )}
        </Group>
        {connected ? (
          <>
            <CopyField label={t(($) => $.settings.eventSources.url)} value={url} />
            <Text size="sm" c="dimmed">
              {t(($) => $.settings.eventSources.keyPrefix, { prefix: keyPrefix })}
            </Text>
          </>
        ) : null}
        {source ? (
          <>
            <Text size="sm" c="dimmed">
              {source.lastDeliveredAt === null ? (
                t(($) => $.settings.eventSources.neverDelivered)
              ) : (
                <>
                  {t(($) => $.settings.eventSources.lastDelivered)}{' '}
                  <RelativeTime value={source.lastDeliveredAt} />
                </>
              )}
            </Text>
            <Switch
              label={t(($) => $.settings.eventSources.serverOnly)}
              description={t(($) => $.settings.eventSources.serverOnlyDescription)}
              checked={source.serverOnly}
              disabled={declare.isPending}
              onChange={(event) =>
                declare.mutate({
                  path: { workspaceId, platform },
                  body: { serverOnly: event.currentTarget.checked },
                })
              }
            />
          </>
        ) : null}
        {issued?.platform === platform ? (
          <OneTimeSecret title={t(($) => $.settings.eventSources.keyNotice)} value={issued.key} />
        ) : null}
      </Stack>
    </Paper>
  )
}

function EventSourceRows({ workspaceId }: { workspaceId: string }) {
  const sources = useSuspenseQuery(siteEventSourcesListOptions({ path: { workspaceId } })).data
  const catalog = useSuspenseQuery(siteConnectionsCatalogOptions({ path: { workspaceId } })).data
  const entries = new Map(
    catalog
      .filter((entry) => entry.capabilities.includes('eventSource'))
      .map((entry) => [entry.providerId, entry]),
  )
  const platforms = [...new Set([...entries.keys(), ...sources.map((source) => source.platform)])]
  const [issued, setIssued] = useState<IssuedKey | null>(null)

  return (
    <Stack>
      {platforms.map((platform) => (
        <EventSourceRow
          key={platform}
          workspaceId={workspaceId}
          platform={platform}
          entry={entries.get(platform)}
          source={sources.find((source) => source.platform === platform)}
          issued={issued}
          onIssued={setIssued}
        />
      ))}
    </Stack>
  )
}

// EventSourcesSection is where an Owner or Admin connects a customer data platform (ADR 0236): it
// lists discovered platforms, issues the Key that connects one (or revokes it), and shows the URL to paste and the Key once.
// The page offers it only with event_sources:manage, as the API refuses everyone else.
export function EventSourcesSection({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  return (
    <Box>
      <Title order={4} mb="xs">
        {t(($) => $.settings.eventSources.title)}
      </Title>
      <Text variant="description" c="dimmed" size="sm" mb="sm">
        {t(($) => $.settings.eventSources.description)}
      </Text>
      <QueryBoundary
        fallback={<TableSkeleton />}
        errorTitle={t(($) => $.settings.eventSources.loadError)}
      >
        <EventSourceRows workspaceId={workspaceId} />
      </QueryBoundary>
    </Box>
  )
}

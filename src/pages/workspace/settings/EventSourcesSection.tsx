import { Box, Button, Group, Paper, Stack, Switch, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { CopyField } from '../../../components/CopyField.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { TableSkeleton } from '../../../components/Skeletons.tsx'
import {
  siteEventSourcesCreateMutation,
  siteEventSourcesListOptions,
  siteEventSourcesRegenerateMutation,
  siteEventSourcesRemoveMutation,
  siteEventSourcesUpdateMutation,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type {
  EventSourcePlatform,
  SiteEventSourceResource,
} from '../../../generated/site/types.gen.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useDeleteResource } from '../../../hooks/useDeleteResource.ts'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'
import { OneTimeSecret } from '../OneTimeSecret.tsx'

// The platforms an Event source receives from (ADR 0236), with the path each is served at.
const PLATFORMS: { platform: EventSourcePlatform; path: string }[] = [
  { platform: 'segment', path: '/sources/segment' },
  { platform: 'rudderstack', path: '/sources/rudderstack' },
]

// A Key just issued, shown once: the section keeps it only while it stays mounted, so a reload
// does not bring it back.
interface IssuedKey {
  platform: EventSourcePlatform
  key: string
}

function EventSourceRow({
  workspaceId,
  platform,
  path,
  source,
  issued,
  onIssued,
}: {
  workspaceId: string
  platform: EventSourcePlatform
  path: string
  source: SiteEventSourceResource | undefined
  issued: IssuedKey | null
  onIssued: (issued: IssuedKey) => void
}) {
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const name = t(($) => $.settings.eventSources.platforms[platform])
  // The URL is the instance's own address: the console is served from it.
  const url = `${window.location.origin}${path}`

  const create = useResourceMutation({
    mutation: siteEventSourcesCreateMutation(),
    errorTitle: t(($) => $.settings.eventSources.createError),
    onDone: (data) => onIssued({ platform, key: data.key }),
  })
  const regenerate = useResourceMutation({
    mutation: siteEventSourcesRegenerateMutation(),
    errorTitle: t(($) => $.settings.eventSources.regenerateError),
    onDone: (data) => onIssued({ platform, key: data.key }),
  })
  const declare = useResourceMutation({
    mutation: siteEventSourcesUpdateMutation(),
    errorTitle: t(($) => $.settings.eventSources.serverOnlyError),
  })
  const remove = useDeleteResource({
    mutation: siteEventSourcesRemoveMutation(),
    workspaceId,
    errorTitle: t(($) => $.settings.eventSources.removeError),
    title: t(($) => $.settings.eventSources.removeConfirmTitle, { platform: name }),
    consequence: t(($) => $.settings.eventSources.removeConfirmDescription),
    confirmLabel: t(($) => $.settings.eventSources.remove),
  })

  const onRegenerate = (id: string) =>
    confirm({
      title: t(($) => $.settings.eventSources.regenerateConfirmTitle, { platform: name }),
      description: t(($) => $.settings.eventSources.regenerateConfirmDescription),
      confirmLabel: t(($) => $.settings.eventSources.regenerate),
      destructive: true,
      onConfirm: () => regenerate.mutate({ path: { workspaceId, id } }),
    })

  return (
    <Paper withBorder p="md">
      <Stack gap="sm">
        <Group justify="space-between">
          <Text fw={600}>{name}</Text>
          {source ? (
            <Group gap="xs">
              <Button
                variant="default"
                size="compact-sm"
                loading={regenerate.isPending}
                onClick={() => onRegenerate(source.id)}
              >
                {t(($) => $.settings.eventSources.regenerate)}
              </Button>
              <Button
                variant="default"
                color="red"
                size="compact-sm"
                onClick={() => remove(source.id, name)}
              >
                {t(($) => $.settings.eventSources.remove)}
              </Button>
            </Group>
          ) : (
            <Button
              size="compact-sm"
              loading={create.isPending}
              onClick={() => create.mutate({ path: { workspaceId }, body: { platform } })}
            >
              {t(($) => $.settings.eventSources.create, { platform: name })}
            </Button>
          )}
        </Group>
        {source ? (
          <>
            <CopyField label={t(($) => $.settings.eventSources.url)} value={url} />
            <Text size="sm" c="dimmed">
              {t(($) => $.settings.eventSources.keyPrefix, { prefix: source.keyPrefix })}
            </Text>
            <Switch
              label={t(($) => $.settings.eventSources.serverOnly)}
              description={t(($) => $.settings.eventSources.serverOnlyDescription)}
              checked={source.serverOnly}
              disabled={declare.isPending}
              onChange={(event) =>
                declare.mutate({
                  path: { workspaceId, id: source.id },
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
  const [issued, setIssued] = useState<IssuedKey | null>(null)

  return (
    <Stack>
      {PLATFORMS.map(({ platform, path }) => (
        <EventSourceRow
          key={platform}
          workspaceId={workspaceId}
          platform={platform}
          path={path}
          source={sources.find((source) => source.platform === platform)}
          issued={issued}
          onIssued={setIssued}
        />
      ))}
    </Stack>
  )
}

// EventSourcesSection is where an Owner or Admin connects a customer data platform (ADR 0236): it
// lists the two platforms, creates an Event source, and shows the URL to paste and the Key once.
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

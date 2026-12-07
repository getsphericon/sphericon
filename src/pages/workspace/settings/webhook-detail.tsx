import { Badge, Button, EmptyState, Group, Stack, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../../components/DataTable.tsx'
import { EventActionName, EventActionNames } from '../../../components/EventActionName.tsx'
import { PageHeader } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { useResourceKind } from '../../../components/resourceKind.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { TableSkeleton } from '../../../components/Skeletons.tsx'
import { TableRefresh } from '../../../components/TableRefresh.tsx'
import { siteWebhooksGetOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteWebhookAttempt } from '../../../generated/site/types.gen.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { Route as listRoute } from '../../../routes/workspaces/$workspaceId/settings/webhooks.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/webhooks_/$webhookId.tsx'
import { WebhookStatus } from '../WebhooksSection.tsx'

function AttemptResult({ attempt }: { attempt: SiteWebhookAttempt }) {
  const { t } = useTranslation()
  const errors = {
    timeout: t(($) => $.settings.webhooks.errorTimeout),
    blocked_address: t(($) => $.settings.webhooks.errorBlockedAddress),
    network: t(($) => $.settings.webhooks.errorNetwork),
  }
  const result =
    attempt.errorKind && attempt.errorKind !== 'http_status'
      ? errors[attempt.errorKind]
      : t(($) => $.settings.webhooks.errorHttpStatus, { status: attempt.httpStatus ?? 0 })
  return <Badge color={attempt.errorKind ? 'red' : 'teal'}>{result}</Badge>
}

function AttemptHistory({ attempts }: { attempts: SiteWebhookAttempt[] }) {
  const { formatDateTime } = useFormat()
  return (
    <Stack p="sm">
      {attempts.toReversed().map((attempt) => (
        <Group key={attempt.id}>
          <Text>{formatDateTime(attempt.createdAt)}</Text>
          <AttemptResult attempt={attempt} />
        </Group>
      ))}
    </Stack>
  )
}

function renderAttemptHistory({ record }: { record: { attempts: SiteWebhookAttempt[] } }) {
  return <AttemptHistory attempts={record.attempts} />
}

function WebhookDetail() {
  const { workspaceId, webhookId } = Route.useParams()
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const listOptions = siteWebhooksGetOptions({ path: { workspaceId, id: webhookId } })
  const { data } = useSuspenseQuery(listOptions)
  const [expanded, setExpanded] = useState<unknown[]>([])
  const kind = useResourceKind('webhook')
  const groups = Map.groupBy(data.recentAttempts ?? [], (row) => row.deliveryId)
  const deliveries = [...groups.values()].flatMap((attempts) =>
    attempts[0] ? [{ latest: attempts[0], attempts }] : [],
  )

  return (
    <Stack>
      <PageHeader title={data.url} kind={kind} />
      {/* Its status leads the line under the header (docs/standards/ui.md, "Page header"). */}
      <Group>
        <WebhookStatus record={data} />
      </Group>
      <Group gap="xs">
        <Text fw={500}>{t(($) => $.settings.webhooks.eventsLabel)}</Text>
        <Text>
          {data.eventTypes.length > 0 ? (
            <EventActionNames actions={data.eventTypes} />
          ) : (
            t(($) => $.settings.webhooks.allEvents)
          )}
        </Text>
      </Group>
      <Title order={2}>{t(($) => $.settings.webhooks.recentDeliveries)}</Title>
      <TableRefresh queryKey={listOptions.queryKey} />
      <DataTable
        withTableBorder
        minHeight={deliveries.length > 0 ? 0 : 200}
        records={deliveries}
        idAccessor={(row) => row.latest.id}
        emptyState={<EmptyState title={t(($) => $.settings.webhooks.noAttempts)} />}
        columns={[
          {
            accessor: 'time',
            title: t(($) => $.settings.webhooks.requestTime),
            render: ({ latest }) => formatDateTime(latest.createdAt),
          },
          {
            accessor: 'event',
            title: t(($) => $.settings.webhooks.testEventLabel),
            render: ({ latest }) => <EventActionName action={latest.eventType} />,
          },
          {
            accessor: 'deliveryId',
            title: t(($) => $.settings.webhooks.deliveryId),
            render: ({ latest }) => latest.deliveryId,
          },
          {
            accessor: 'status',
            title: t(($) => $.settings.webhooks.statusColumn),
            render: ({ latest }) => <AttemptResult attempt={latest} />,
          },
          {
            accessor: 'attempts',
            title: t(($) => $.settings.webhooks.recentAttempts),
            render: ({ latest, attempts }) =>
              attempts.length === 1 ? (
                attempts.length
              ) : (
                <Button
                  size="compact-xs"
                  variant="subtle"
                  aria-expanded={expanded.includes(latest.id)}
                  // The row would toggle it back: a control of an expandable row stops its click.
                  onClick={(event) => {
                    event.stopPropagation()
                    setExpanded(expanded.includes(latest.id) ? [] : [latest.id])
                  }}
                >
                  {t(($) => $.settings.webhooks.showAttempts, { count: attempts.length })}
                </Button>
              ),
          },
        ]}
        // A delivery tried more than once opens its attempts under it, by a click on the row or
        // its button.
        rowClick={{
          expand: {
            expandable: ({ record }) => record.attempts.length > 1,
            expanded: { recordIds: expanded, onRecordIdsChange: setExpanded },
            content: renderAttemptHistory,
          },
        }}
      />
    </Stack>
  )
}

export function WebhookDetailPage() {
  const { workspaceId } = Route.useParams()
  const { t } = useTranslation()
  return (
    <Stack>
      <AnchorLink to={listRoute.to} params={{ workspaceId }}>
        {t(($) => $.settings.nav.webhooks)}
      </AnchorLink>
      <QueryBoundary
        fallback={<TableSkeleton />}
        errorTitle={t(($) => $.settings.webhooks.loadError)}
      >
        <WebhookDetail />
      </QueryBoundary>
    </Stack>
  )
}

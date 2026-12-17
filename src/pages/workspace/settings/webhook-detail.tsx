import { Badge, DataList, EmptyState, Group, Stack, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { CopyTextButton } from '../../../components/CopyTextButton.tsx'
import { DataTable } from '../../../components/DataTable.tsx'
import { EventActionName } from '../../../components/EventActionName.tsx'
import { PageHeader } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { TableSkeleton } from '../../../components/Skeletons.tsx'
import { StatusLine } from '../../../components/StatusLine.tsx'
import { siteWebhooksGetOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteWebhookAttempt } from '../../../generated/site/types.gen.ts'
import { useAuditLogOffered } from '../../../hooks/useAuditLogOffered.ts'
import { useEventActionLabel } from '../../../hooks/useEventActionLabel.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { Route as listRoute } from '../../../routes/workspaces/$workspaceId/settings/webhooks.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/webhooks_/$webhookId.tsx'
import { WebhookActionsMenu, WebhookEvents, WebhookStatus } from '../WebhooksSection.tsx'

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

function WebhookDetail() {
  const { workspaceId, webhookId } = Route.useParams()
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const labelOf = useEventActionLabel()
  const listOptions = siteWebhooksGetOptions({ path: { workspaceId, id: webhookId } })
  const { data } = useSuspenseQuery(listOptions)

  const navigate = Route.useNavigate()
  const historyOffered = useAuditLogOffered(workspaceId)
  const groups = Map.groupBy(data.recentAttempts ?? [], (row) => row.deliveryId)
  const deliveries = [...groups.values()].flatMap((attempts) =>
    attempts[0] ? [{ latest: attempts[0], attempts }] : [],
  )

  return (
    <Stack>
      <PageHeader title={t(($) => $.kinds.webhook)}>
        {/* The page's menu holds the actions of the endpoint's row (docs/standards/ui.md, "Page
            header"); a deleted endpoint leaves for the list. */}
        <WebhookActionsMenu
          onPage
          workspaceId={workspaceId}
          record={data}
          history={historyOffered}
          onDeleted={async () => {
            await navigate({ to: listRoute.to, params: { workspaceId } })
          }}
        />
      </PageHeader>
      <StatusLine status={<WebhookStatus record={data} />} updatedAt={data.updatedAt}>
        <WebhookEvents eventTypes={data.eventTypes} />
      </StatusLine>
      <DataList>
        <DataList.Item>
          <DataList.ItemLabel>{t(($) => $.settings.webhooks.urlLabel)}</DataList.ItemLabel>
          <DataList.ItemValue>{data.url}</DataList.ItemValue>
        </DataList.Item>
        <DataList.Item>
          <DataList.ItemLabel>{t(($) => $.settings.webhooks.secret)}</DataList.ItemLabel>
          <DataList.ItemValue>
            <CopyTextButton value={data.secret} label={t(($) => $.settings.webhooks.copySecret)} />
          </DataList.ItemValue>
        </DataList.Item>
      </DataList>
      <Title order={2}>{t(($) => $.settings.webhooks.recentDeliveries)}</Title>

      <DataTable
        refreshQueryKey={listOptions.queryKey}
        data={deliveries}
        // By the latest attempt, so an open delivery stays open when the attempts come again.
        getRowId={(row) => row.latest.id}
        emptyState={<EmptyState title={t(($) => $.settings.webhooks.noAttempts)} />}
        columns={[
          {
            id: 'time',
            header: t(($) => $.settings.webhooks.requestTime),
            cell: ({ row: { original: delivery } }) => formatDateTime(delivery.latest.createdAt),
          },
          {
            id: 'event',
            accessorFn: (delivery) =>
              delivery.latest.eventType + ' ' + labelOf(delivery.latest.eventType),
            header: t(($) => $.settings.webhooks.testEventLabel),
            cell: ({ row: { original: delivery } }) => (
              <EventActionName action={delivery.latest.eventType} />
            ),
          },
          {
            accessorKey: 'latest.deliveryId',
            header: t(($) => $.settings.webhooks.deliveryId),
            cell: ({ row: { original: delivery } }) => delivery.latest.deliveryId,
          },
          {
            id: 'status',
            header: t(($) => $.settings.webhooks.statusColumn),
            cell: ({ row: { original: delivery } }) => <AttemptResult attempt={delivery.latest} />,
          },
          {
            id: 'attempts',
            header: t(($) => $.settings.webhooks.recentAttempts),
            meta: { align: 'end' },
            cell: ({ row: { original: delivery } }) => delivery.attempts.length,
          },
        ]}
        // A delivery tried more than once opens its attempts under it, by a click on the row or
        // its chevron.
        rowClick={{
          expand: {
            canExpand: (delivery) => delivery.attempts.length > 1,
            content: (delivery) => <AttemptHistory attempts={delivery.attempts} />,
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

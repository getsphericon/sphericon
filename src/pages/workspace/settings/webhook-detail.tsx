import { DataList, Menu, Stack } from '@mantine/core'
import { DataGrid, selectFilterFn } from '@mantine/data-grid'
import { IconSend } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { CopyTextButton } from '../../../components/CopyTextButton.tsx'
import { EventActionName } from '../../../components/EventActionName.tsx'
import { Icon } from '../../../components/Icon.tsx'
import { PagedTable } from '../../../components/PagedTable.tsx'
import { PageHeader } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../../components/RowActionsMenu.tsx'
import { TableSkeleton } from '../../../components/Skeletons.tsx'
import { StatusIndicator } from '../../../components/StatusIndicator.tsx'
import { WebhookAttemptOutcome as zWebhookAttemptOutcome } from '../../../generated/site-orval/forms.ts'
import type {
  SiteWebhookAttempt,
  WebhookAttemptOrigin,
  WebhookAttemptOutcome,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteWebhookAttemptsListQueryOptions,
  getSiteWebhooksGetSuspenseQueryOptions,
  useSiteWebhookRedeliveriesCreate,
} from '../../../generated/site-orval/site-webhooks/site-webhooks.ts'
import { useAuditLogOffered } from '../../../hooks/useAuditLogOffered.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { Route as listRoute } from '../../../routes/workspaces/$workspaceId/settings/webhooks.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/webhooks_/$webhookId.tsx'
import { withPage } from '../../../searchSchemas.ts'
import { webhookAttemptsListParams } from '../../../utils/listParams.ts'
import { WebhookActions, WebhookEvents, WebhookStatus } from '../WebhooksSection.tsx'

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
  return <StatusIndicator type={attempt.errorKind ? 'error' : 'success'}>{result}</StatusIndicator>
}

// The endpoint's attempts, newest first, paged by number with the outcome filter in the route's
// search. A row's menu sends its delivery again.
function Attempts({ workspaceId, webhookId }: { workspaceId: string; webhookId: string }) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const actionFeedback = useMutationFeedback()
  const search = Route.useSearch()
  const navigate = Route.useNavigate()
  const redeliver = useSiteWebhookRedeliveriesCreate({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.settings.webhooks.redeliveryQueued)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.webhooks.redeliveryError),
        ),
    },
  })
  const origins: Record<WebhookAttemptOrigin, string> = {
    schedule: t(($) => $.settings.webhooks.originSchedule),
    redelivery: t(($) => $.settings.webhooks.originRedelivery),
    test: t(($) => $.settings.webhooks.originTest),
  }
  const outcomes: Record<WebhookAttemptOutcome, string> = {
    delivered: t(($) => $.settings.webhooks.outcomeDelivered),
    failed: t(($) => $.settings.webhooks.outcomeFailed),
  }

  return (
    <PagedTable
      onPageChange={(next) => void navigate({ search: withPage(next) })}
      options={getSiteWebhookAttemptsListQueryOptions(
        workspaceId,
        webhookId,
        webhookAttemptsListParams(search),
      )}
      search={search}
      loadErrorTitle={t(($) => $.settings.webhooks.attemptsLoadError)}
      collection={t(($) => $.settings.webhooks.attempts)}
      pageHeader={{
        order: 2,
        toolbar: (
          <DataGrid.SelectFilter
            column="outcome"
            multiple={false}
            data={zWebhookAttemptOutcome.options.map((value) => ({
              value,
              label: outcomes[value],
            }))}
          />
        ),
      }}
      empty={{ title: t(($) => $.settings.webhooks.noAttempts) }}
      rowClick="none"
      columns={[
        {
          id: 'time',
          header: t(($) => $.settings.webhooks.requestTime),
          cell: ({ row: { original: attempt } }) => formatDateTime(attempt.createdAt),
        },
        {
          id: 'event',
          header: t(($) => $.settings.webhooks.eventColumn),
          cell: ({ row: { original: attempt } }) => <EventActionName action={attempt.eventType} />,
        },
        {
          accessorKey: 'deliveryId',
          header: t(($) => $.settings.webhooks.deliveryId),
        },
        {
          id: 'origin',
          header: t(($) => $.settings.webhooks.originColumn),
          cell: ({ row: { original: attempt } }) => origins[attempt.origin],
        },
        {
          accessorKey: 'outcome',
          header: t(($) => $.settings.webhooks.outcomeColumn),
          filterFn: selectFilterFn,
          cell: ({ row: { original: attempt } }) => <AttemptResult attempt={attempt} />,
        },
        {
          id: 'actions',
          header: '',
          meta: { type: 'actions' },
          cell: ({ row: { original: attempt } }) => (
            <RowActionsMenu>
              <Menu.Item
                leftSection={<Icon icon={IconSend} />}
                onClick={() =>
                  redeliver.mutate({
                    workspaceId,
                    webhookId,
                    data: { deliveryId: attempt.deliveryId },
                  })
                }
              >
                {t(($) => $.settings.webhooks.redeliver)}
              </Menu.Item>
            </RowActionsMenu>
          ),
        },
      ]}
    />
  )
}

function WebhookDetail() {
  const { workspaceId, webhookId } = Route.useParams()
  const { t } = useTranslation()
  const { data } = useSuspenseQuery(getSiteWebhooksGetSuspenseQueryOptions(workspaceId, webhookId))

  const navigate = Route.useNavigate()
  const historyOffered = useAuditLogOffered(workspaceId)

  return (
    <Stack>
      <PageHeader
        description="webhooks"
        trail={
          <AnchorLink to={listRoute.to} params={{ workspaceId }}>
            {t(($) => $.settings.nav.webhooks)}
          </AnchorLink>
        }
        title={t(($) => $.kinds.webhook)}
        rightSection={<WebhookStatus record={data} />}
      >
        <WebhookActions
          onPage
          workspaceId={workspaceId}
          record={data}
          history={historyOffered}
          onDeleted={async () => {
            await navigate({ to: listRoute.to, params: { workspaceId } })
          }}
        />
      </PageHeader>
      <DataList>
        <DataList.Item>
          <DataList.ItemLabel>{t(($) => $.settings.webhooks.urlLabel)}</DataList.ItemLabel>
          <DataList.ItemValue>{data.url}</DataList.ItemValue>
        </DataList.Item>
        <DataList.Item>
          <DataList.ItemLabel>{t(($) => $.settings.webhooks.eventsLabel)}</DataList.ItemLabel>
          <DataList.ItemValue>
            <WebhookEvents eventTypes={data.eventTypes} />
          </DataList.ItemValue>
        </DataList.Item>
        <DataList.Item>
          <DataList.ItemLabel>{t(($) => $.settings.webhooks.secret)}</DataList.ItemLabel>
          <DataList.ItemValue>
            <CopyTextButton
              value={data.secret}
              size="compact-sm"
              label={t(($) => $.settings.webhooks.copySecret)}
            />
          </DataList.ItemValue>
        </DataList.Item>
      </DataList>
      <Attempts workspaceId={workspaceId} webhookId={webhookId} />
    </Stack>
  )
}

export function WebhookDetailPage() {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<TableSkeleton />}
      errorTitle={t(($) => $.settings.webhooks.loadError)}
    >
      <WebhookDetail />
    </QueryBoundary>
  )
}

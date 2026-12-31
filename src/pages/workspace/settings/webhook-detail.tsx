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
import { SettingItem } from '../../../components/Setting.tsx'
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
import { useStillHere } from '../../../hooks/useStillHere.ts'
import { Route as listRoute } from '../../../routes/workspaces/$workspaceId/settings/webhooks.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/webhooks_/$webhookId.tsx'
import { withPage } from '../../../searchSchemas.ts'
import { webhookAttemptsListParams } from '../../../utils/listParams.ts'
import { useDeliveryErrorCheck, useDeliveryErrorText } from '../useDeliveryErrorText.ts'
import { ExcludedTokens } from '../WebhookExcludedTokens.tsx'
import { WebhookActions, WebhookEvents, WebhookStatus } from '../WebhooksSection.tsx'

function AttemptResult({ attempt }: { attempt: SiteWebhookAttempt }) {
  const errorText = useDeliveryErrorText()
  const errorCheck = useDeliveryErrorCheck()
  const kind = attempt.errorKind ?? 'http_status'
  const result = errorText(kind, attempt.httpStatus)
  return (
    <StatusIndicator type={attempt.errorKind ? 'error' : 'success'} details={[errorCheck(kind)]}>
      {result}
    </StatusIndicator>
  )
}

// The endpoint's attempts, newest first, paged by number with the outcome filter in the route's
// search. A row's menu sends its delivery again.
function Attempts({
  workspaceId,
  webhookId,
  pausedUntil,
}: {
  workspaceId: string
  webhookId: string
  pausedUntil: string | null
}) {
  const { t } = useTranslation()
  const { formatDateTime, formatZonedDateTime } = useFormat()
  const actionFeedback = useMutationFeedback()
  const search = Route.useSearch()
  const navigate = Route.useNavigate()
  const redeliver = useSiteWebhookRedeliveriesCreate({
    mutation: {
      onSuccess: () =>
        actionFeedback.success(
          pausedUntil
            ? t(($) => $.settings.webhooks.redeliveryQueuedPaused, {
                time: formatZonedDateTime(pausedUntil),
              })
            : t(($) => $.settings.webhooks.redeliveryQueued),
        ),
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
  const stillHere = useStillHere()
  const historyOffered = useAuditLogOffered(workspaceId)
  const { formatNumber } = useFormat()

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
            if (stillHere()) {
              await navigate({ to: listRoute.to, params: { workspaceId } })
            }
          }}
        />
      </PageHeader>
      <DataList>
        <SettingItem label={t(($) => $.settings.webhooks.urlLabel)}>{data.url}</SettingItem>
        <SettingItem label={t(($) => $.settings.webhooks.eventsLabel)}>
          <WebhookEvents eventTypes={data.eventTypes} />
        </SettingItem>
        <SettingItem label={t(($) => $.settings.webhooks.excludedTokensLabel)}>
          {data.excludedApiTokenIds.length > 0 ? (
            <ExcludedTokens workspaceId={workspaceId} tokenIds={data.excludedApiTokenIds} />
          ) : (
            '-'
          )}
        </SettingItem>
        {data.waitingDeliveries ? (
          <SettingItem label={t(($) => $.settings.webhooks.waitingDeliveries)}>
            {formatNumber(data.waitingDeliveries)}
          </SettingItem>
        ) : null}
        <SettingItem label={t(($) => $.settings.webhooks.secret)}>
          <CopyTextButton
            value={data.secret}
            size="compact-sm"
            label={t(($) => $.settings.webhooks.copySecret)}
          />
        </SettingItem>
      </DataList>
      <Attempts workspaceId={workspaceId} webhookId={webhookId} pausedUntil={data.pausedUntil} />
    </Stack>
  )
}

export function WebhookDetailPage() {
  const { webhookId } = Route.useParams()
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<TableSkeleton />}
      errorTitle={t(($) => $.settings.webhooks.loadError)}
    >
      <WebhookDetail key={webhookId} />
    </QueryBoundary>
  )
}

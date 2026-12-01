import {
  EmptyState,
  Alert,
  Badge,
  Button,
  Group,
  Menu,
  Modal,
  MultiSelect,
  Select,
  Stack,
  Text,
  TextInput,
} from '@mantine/core'
import { useForm } from '@mantine/form'
import { modals } from '@mantine/modals'
import { IconKey, IconPower, IconSend, IconTrash } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { CopyTextButton } from '../../components/CopyTextButton.tsx'
import { DataTable } from '../../components/DataTable.tsx'
import { DetailsBadge } from '../../components/DetailsBadge.tsx'
import { EventActionNames, EventActionOption } from '../../components/EventActionName.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import { TableRefresh } from '../../components/TableRefresh.tsx'
import {
  siteWebhooksCreateMutation,
  siteWebhooksDeleteMutation,
  siteWebhooksListOptions,
  siteWebhooksRegenerateSecretMutation,
  siteWebhooksTestMutation,
  siteWebhooksUpdateMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { SystemEventAction } from '../../generated/site/types.gen.ts'
import type {
  CreateWebhookInput,
  SiteWebhookEndpointResource,
  WebhookFailure,
  WebhookTestResult,
} from '../../generated/site/types.gen.ts'
import { useAuditLogOffered } from '../../hooks/useAuditLogOffered.ts'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useEventActionLabel } from '../../hooks/useEventActionLabel.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as webhookRoute } from '../../routes/workspaces/$workspaceId/settings/webhooks_/$webhookId.tsx'
import { AUDIT_TARGET_WEBHOOK_ENDPOINT } from '../../utils/auditFilter.ts'
import {
  AUDIT_ENTRY_EVENT,
  CONTACT_CHANGE_ACTIONS,
  EMAIL_ENGAGEMENT_ACTIONS,
  ENROLLMENT_ACTIONS,
  SMS_ACTIONS,
  TELEGRAM_ACTIONS,
} from '../../utils/systemEvents.ts'
import { HistoryMenuItem } from './AuditLogSection.tsx'

// The domain events an endpoint can subscribe to. An empty selection means all customer
// events; audit.entry (Enterprise) is never included and must be chosen explicitly.
const EVENT_OPTIONS = [
  SystemEventAction.CONTACT_CREATED,
  SystemEventAction.CONTACT_ERASED,
  ...CONTACT_CHANGE_ACTIONS,
  ...EMAIL_ENGAGEMENT_ACTIONS,
  ...ENROLLMENT_ACTIONS,
  ...TELEGRAM_ACTIONS,
  ...SMS_ACTIONS,
  AUDIT_ENTRY_EVENT,
] as const

// useFailureSummary says why an endpoint's deliveries fail, how many in a row and since when.
function useFailureSummary() {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  return (failure: WebhookFailure) =>
    t(($) => $.settings.webhooks.failureSummary, {
      reason: {
        timeout: t(($) => $.settings.webhooks.errorTimeout),
        blocked_address: t(($) => $.settings.webhooks.errorBlockedAddress),
        http_status: t(($) => $.settings.webhooks.errorHttpStatus, {
          status: failure.status ?? 0,
        }),
        network: t(($) => $.settings.webhooks.errorNetwork),
      }[failure.kind],
      count: failure.consecutiveFailures,
      since: formatDateTime(failure.since),
    })
}

// WebhookStatus is the one status of an endpoint: Disabled wins over Failing, and the reason,
// the time it was turned off and the failing deliveries open in the badge's popover.
export function WebhookStatus({ record }: { record: SiteWebhookEndpointResource }) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const failureSummary = useFailureSummary()
  const failure = record.failure ? failureSummary(record.failure) : null

  if (!record.enabled) {
    const reason = record.disabledReason
      ? {
          owner: t(($) => $.settings.webhooks.disabledOwner),
          gone: t(($) => $.settings.webhooks.disabledGone),
          persistent_failure: t(($) => $.settings.webhooks.disabledPersistentFailure),
        }[record.disabledReason]
      : null
    return (
      <DetailsBadge
        variant="light"
        color="gray"
        details={[
          reason && record.disabledAt ? `${reason} (${formatDateTime(record.disabledAt)})` : reason,
          failure,
        ]}
      >
        {t(($) => $.settings.webhooks.disabled)}
      </DetailsBadge>
    )
  }
  if (failure !== null) {
    return (
      <DetailsBadge variant="light" color="red" details={[failure]}>
        {t(($) => $.settings.webhooks.failing)}
      </DetailsBadge>
    )
  }
  return (
    <Badge variant="light" color="teal">
      {t(($) => $.settings.webhooks.enabled)}
    </Badge>
  )
}

// A sample can be sent for any customer event; audit.entry is Enterprise and has no sample.
const TEST_EVENT_OPTIONS = EVENT_OPTIONS.filter((name) => name !== AUDIT_ENTRY_EVENT)

function TestResultAlert({ result }: { result: WebhookTestResult }) {
  const { t } = useTranslation()
  if (result.delivered) {
    return (
      <Alert color="teal" mt="md">
        {t(($) => $.settings.webhooks.testDelivered, { status: result.status ?? 0 })}
      </Alert>
    )
  }
  const reason = {
    timeout: t(($) => $.settings.webhooks.errorTimeout),
    blocked_address: t(($) => $.settings.webhooks.errorBlockedAddress),
    http_status: t(($) => $.settings.webhooks.errorHttpStatus, { status: result.status ?? 0 }),
    network: t(($) => $.settings.webhooks.errorNetwork),
  }[result.kind ?? 'network']
  return (
    <Alert color="red" mt="md">
      {t(($) => $.settings.webhooks.testFailed, { reason })}
    </Alert>
  )
}

function TestEventModal({
  workspaceId,
  id,
  onClose,
}: {
  workspaceId: string
  id: string | null
  onClose: () => void
}) {
  const { t } = useTranslation()
  const labelOf = useEventActionLabel()
  const [eventType, setEventType] = useState<string | null>(TEST_EVENT_OPTIONS[0] ?? null)
  const [result, setResult] = useState<WebhookTestResult | null>(null)

  const testMutation = useResourceMutation({
    mutation: siteWebhooksTestMutation(),
    errorTitle: t(($) => $.settings.webhooks.testError),
    onDone: (data) => setResult(data),
  })

  return (
    <Modal
      opened={id !== null}
      onClose={() => {
        onClose()
        setResult(null)
      }}
      title={t(($) => $.settings.webhooks.sendTestTitle)}
    >
      <Stack gap="sm">
        <Text size="sm" c="dimmed">
          {t(($) => $.settings.webhooks.sendTestHint)}
        </Text>
        <Select
          label={t(($) => $.settings.webhooks.testEventLabel)}
          data={TEST_EVENT_OPTIONS.map((name) => ({ value: name, label: labelOf(name) }))}
          renderOption={({ option }) => <EventActionOption action={option.value} />}
          value={eventType}
          onChange={setEventType}
          allowDeselect={false}
        />
        <Button
          loading={testMutation.isPending}
          disabled={eventType === null || id === null}
          onClick={() => {
            if (eventType !== null && id !== null) {
              testMutation.mutate({ path: { workspaceId, id }, body: { eventType } })
            }
          }}
        >
          {t(($) => $.settings.webhooks.sendTestSubmit)}
        </Button>
      </Stack>
      {result ? <TestResultAlert result={result} /> : null}
    </Modal>
  )
}

// WebhooksTable lists the endpoints; the section's boundary shows the load and its failure.
function WebhooksTable({
  workspaceId,
  onTest,
  onRegenerate,
  onToggle,
  onDelete,
}: {
  workspaceId: string
  onTest: (id: string) => void
  onRegenerate: (id: string) => void
  onToggle: (record: SiteWebhookEndpointResource) => void
  onDelete: (record: { id: string; url: string }) => void
}) {
  const { t } = useTranslation()
  const records = useSuspenseQuery(siteWebhooksListOptions({ path: { workspaceId } })).data.items
  const navigate = useNavigate()
  const historyOffered = useAuditLogOffered(workspaceId, records.length > 0)

  return (
    <DataTable
      minHeight={records.length === 0 ? 200 : 0}
      withTableBorder
      highlightOnHover
      onRowClick={({ record, event }) => {
        const target = event.target
        if (
          !(target instanceof Element) ||
          !event.currentTarget.contains(target) ||
          target.closest('a,button,[role="menuitem"],[role="dialog"]')
        ) {
          return
        }
        void navigate({ to: webhookRoute.to, params: { workspaceId, webhookId: record.id } })
      }}
      records={records}
      idAccessor="id"
      columns={[
        {
          accessor: 'url',
          title: t(($) => $.settings.webhooks.urlColumn),
          render: (record) => (
            <AnchorLink to={webhookRoute.to} params={{ workspaceId, webhookId: record.id }}>
              {record.url}
            </AnchorLink>
          ),
        },
        {
          accessor: 'eventTypes',
          title: t(($) => $.settings.webhooks.eventsLabel),
          render: (record) =>
            record.eventTypes.length === 0 ? (
              t(($) => $.settings.webhooks.allEvents)
            ) : (
              <EventActionNames actions={record.eventTypes} />
            ),
        },
        {
          accessor: 'enabled',
          title: t(($) => $.settings.webhooks.statusColumn),
          render: (record) => <WebhookStatus record={record} />,
        },
        {
          accessor: 'secret',
          title: t(($) => $.settings.webhooks.secret),
          render: (record) => (
            <CopyTextButton
              value={record.secret}
              size="compact-xs"
              label={t(($) => $.settings.webhooks.copySecret)}
            />
          ),
        },
        {
          accessor: 'actions',
          title: '',
          render: (record) => (
            <Group justify="flex-end">
              <RowActionsMenu>
                {historyOffered ? (
                  <HistoryMenuItem
                    workspaceId={workspaceId}
                    targetType={AUDIT_TARGET_WEBHOOK_ENDPOINT}
                    targetId={record.id}
                  />
                ) : null}
                <Menu.Item leftSection={<IconSend size={16} />} onClick={() => onTest(record.id)}>
                  {t(($) => $.settings.webhooks.sendTest)}
                </Menu.Item>
                <Menu.Item
                  leftSection={<IconKey size={16} />}
                  onClick={() => onRegenerate(record.id)}
                >
                  {t(($) => $.settings.webhooks.regenerate)}
                </Menu.Item>
                <Menu.Item leftSection={<IconPower size={16} />} onClick={() => onToggle(record)}>
                  {record.enabled
                    ? t(($) => $.settings.webhooks.disable)
                    : t(($) => $.settings.webhooks.enable)}
                </Menu.Item>
                <Menu.Item
                  leftSection={<IconTrash size={16} />}
                  color="red"
                  onClick={() => onDelete(record)}
                >
                  {t(($) => $.settings.webhooks.delete)}
                </Menu.Item>
              </RowActionsMenu>
            </Group>
          ),
        },
      ]}
      emptyState={<EmptyState title={t(($) => $.settings.webhooks.empty)} />}
    />
  )
}

export function WebhooksSection({
  workspaceId,
  createOpened,
  closeCreate,
}: {
  workspaceId: string
  createOpened: boolean
  closeCreate: () => void
}) {
  const { t } = useTranslation()
  const labelOf = useEventActionLabel()
  const [testingId, setTestingId] = useState<string | null>(null)

  const form = useForm<Required<Pick<CreateWebhookInput, 'url' | 'eventTypes'>>>({
    initialValues: { url: '', eventTypes: [] },
  })

  const createMutation = useResourceMutation({
    mutation: siteWebhooksCreateMutation(),
    errorTitle: t(($) => $.settings.webhooks.createError),
    onDone: () => {
      form.reset()
      closeCreate()
    },
  })

  const updateMutation = useResourceMutation({
    mutation: siteWebhooksUpdateMutation(),
    errorTitle: t(($) => $.settings.webhooks.saveError),
    // A refused toggle (the row changed since the list read it) still says why, and reads the list
    // again so the next one is made on what is stored.
    rereadOnError: true,
  })

  const deleteEndpoint = useDeleteResource({
    mutation: siteWebhooksDeleteMutation(),
    workspaceId,
    errorTitle: t(($) => $.settings.webhooks.deleteError),
    title: t(($) => $.settings.webhooks.deleteConfirmTitle),
    consequence: t(($) => $.settings.webhooks.deleteConfirmDescription),
  })

  const regenerateMutation = useResourceMutation({
    mutation: siteWebhooksRegenerateSecretMutation(),
    successMessage: t(($) => $.settings.webhooks.regenerated),
    errorTitle: t(($) => $.settings.webhooks.regenerateError),
  })

  const onRegenerate = (id: string) => {
    modals.openConfirmModal({
      title: t(($) => $.settings.webhooks.regenerateConfirmTitle),
      children: <Text>{t(($) => $.settings.webhooks.regenerateConfirmBody)}</Text>,
      labels: {
        cancel: t(($) => $.actions.cancel),
        confirm: t(($) => $.settings.webhooks.regenerate),
      },
      confirmProps: { color: 'red' },
      onConfirm: () => regenerateMutation.mutate({ path: { workspaceId, id } }),
    })
  }

  // Turning an endpoint on or off from the list writes that alone, on the revision the row shows
  // (ADR 0119): a row someone changed meanwhile is refused, and the list refetches.
  const onToggle = (record: SiteWebhookEndpointResource) =>
    updateMutation.mutate({
      path: { workspaceId, id: record.id },
      body: { revision: record.revision, enabled: !record.enabled },
    })

  const onDelete = ({ id, url }: { id: string; url: string }) => deleteEndpoint(id, url)

  return (
    <Stack>
      <TableRefresh queryKey={siteWebhooksListOptions({ path: { workspaceId } }).queryKey} />
      <QueryBoundary
        fallback={<TableSkeleton />}
        errorTitle={t(($) => $.settings.webhooks.loadError)}
      >
        <WebhooksTable
          workspaceId={workspaceId}
          onTest={setTestingId}
          onRegenerate={onRegenerate}
          onToggle={onToggle}
          onDelete={onDelete}
        />
      </QueryBoundary>

      <Modal
        opened={createOpened}
        onClose={closeCreate}
        title={t(($) => $.settings.webhooks.create)}
      >
        <form
          onSubmit={form.onSubmit((values) =>
            createMutation.mutate({
              path: { workspaceId },
              body: { url: values.url.trim(), eventTypes: values.eventTypes },
            }),
          )}
        >
          <Stack>
            <TextInput
              label={t(($) => $.settings.webhooks.urlLabel)}
              placeholder="https://example.com/hook"
              required
              data-autofocus
              {...form.getInputProps('url')}
            />
            <MultiSelect
              label={t(($) => $.settings.webhooks.eventsLabel)}
              description={t(($) => $.settings.webhooks.eventsHint)}
              data={EVENT_OPTIONS.map((name) => ({ value: name, label: labelOf(name) }))}
              renderOption={({ option }) => <EventActionOption action={option.value} />}
              {...form.getInputProps('eventTypes')}
            />
            <Button type="submit" loading={createMutation.isPending}>
              {t(($) => $.settings.webhooks.create)}
            </Button>
          </Stack>
        </form>
      </Modal>
      <TestEventModal workspaceId={workspaceId} id={testingId} onClose={() => setTestingId(null)} />
    </Stack>
  )
}

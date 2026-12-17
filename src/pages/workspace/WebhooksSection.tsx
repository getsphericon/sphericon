import {
  Alert,
  Badge,
  Button,
  HoverCard,
  Menu,
  Modal,
  ScrollArea,
  Stack,
  Text,
} from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import { IconInfoCircle, IconKey, IconPower, IconSend, IconTrash } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { linkOptions } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { DetailsBadge } from '../../components/DetailsBadge.tsx'
import { EventActionName, EventActionOption } from '../../components/EventActionName.tsx'
import { headerControl } from '../../components/headerControl.ts'
import { PagedTable } from '../../components/PagedTable.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { ResourceActionsChevron } from '../../components/ResourceActionsChevron.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { RowLink } from '../../components/RowLink.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteWebhooksCreateMutation,
  siteWebhooksDeleteMutation,
  siteWebhooksRegenerateSecretMutation,
  siteWebhooksTestMutation,
  siteWebhooksUpdateMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { SystemEventAction } from '../../generated/site/types.gen.ts'
import type {
  CreateWebhookInput,
  SiteWebhookEndpointResource,
  WebhookErrorKind,
  WebhookFailure,
  WebhookTestResult,
} from '../../generated/site/types.gen.ts'
import { zCreateWebhookInput, zSiteWebhooksTestBody } from '../../generated/site/zod.gen.ts'
import { useAuditLogOffered } from '../../hooks/useAuditLogOffered.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useEventActionGroups } from '../../hooks/useEventActionLabel.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as listRoute } from '../../routes/workspaces/$workspaceId/settings/webhooks.tsx'
import { Route as webhookRoute } from '../../routes/workspaces/$workspaceId/settings/webhooks_/$webhookId.tsx'
import { withPage } from '../../searchSchemas.ts'
import { labelledActionFilter } from '../../utils/actionFilter.ts'
import { AUDIT_TARGET_WEBHOOK_ENDPOINT } from '../../utils/auditFilter.ts'
import { webhooksListQuery } from '../../utils/listQueries.ts'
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

// useDeliveryErrorText says why a delivery failed, from its kind and the status the receiver
// answered.
function useDeliveryErrorText() {
  const { t } = useTranslation()
  return (kind: WebhookErrorKind, status: number | undefined) =>
    ({
      timeout: t(($) => $.settings.webhooks.errorTimeout),
      blocked_address: t(($) => $.settings.webhooks.errorBlockedAddress),
      http_status: t(($) => $.settings.webhooks.errorHttpStatus, { status: status ?? 0 }),
      network: t(($) => $.settings.webhooks.errorNetwork),
    })[kind]
}

// useFailureSummary says why an endpoint's deliveries fail, how many in a row and since when.
function useFailureSummary() {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const errorText = useDeliveryErrorText()
  return (failure: WebhookFailure) =>
    t(($) => $.settings.webhooks.failureSummary, {
      reason: errorText(failure.kind, failure.status),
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

type TestEventValues = z.input<typeof zSiteWebhooksTestBody>

function TestResultAlert({ result }: { result: WebhookTestResult }) {
  const { t } = useTranslation()
  const errorText = useDeliveryErrorText()
  if (result.delivered) {
    return (
      <Alert color="teal" mt="md">
        {t(($) => $.settings.webhooks.testDelivered, { status: result.status ?? 0 })}
      </Alert>
    )
  }
  const reason = errorText(result.kind ?? 'network', result.status)
  return (
    <Alert color="red" mt="md">
      {t(($) => $.settings.webhooks.testFailed, { reason })}
    </Alert>
  )
}

// The test event's own small form (ADR 0203): the event type a sample is sent for, the first one
// to start with. A refusal of it shows under it, and one that names no field is the toast; what
// the receiver answered is the result under the form. Send waits only for an endpoint to test.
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
  const eventGroups = useEventActionGroups()
  const [result, setResult] = useState<WebhookTestResult | null>(null)
  const start: TestEventValues = { eventType: TEST_EVENT_OPTIONS[0] ?? '' }
  const form = useAppForm({
    defaultValues: start,
    validators: {
      onDynamic: zSiteWebhooksTestBody,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, send(value)),
    },
  })
  const testMutation = useResourceMutation({
    mutation: siteWebhooksTestMutation(),
    errorTitle: t(($) => $.settings.webhooks.testError),
    form,
    onDone: (data) => setResult(data),
  })
  async function send(value: TestEventValues) {
    if (id !== null) {
      await testMutation.mutateAsync({ path: { workspaceId, id }, body: value })
    }
  }

  return (
    <Modal
      opened={id !== null}
      onClose={() => {
        onClose()
        setResult(null)
      }}
      title={t(($) => $.settings.webhooks.sendTestTitle)}
    >
      <SaveForm form={form} pending={testMutation.isPending}>
        <Stack gap="sm">
          <Text variant="description" size="sm" c="dimmed">
            {t(($) => $.settings.webhooks.sendTestHint)}
          </Text>
          <form.AppField name="eventType">
            {(f) => (
              <f.SelectField
                label={t(($) => $.settings.webhooks.testEventLabel)}
                data={eventGroups(TEST_EVENT_OPTIONS)}
                renderOption={({ option }) => <EventActionOption action={option.value} />}
                searchable
                filter={labelledActionFilter}
                allowDeselect={false}
              />
            )}
          </form.AppField>
          <Button type="submit" loading={testMutation.isPending} disabled={id === null}>
            {t(($) => $.settings.webhooks.sendTestSubmit)}
          </Button>
        </Stack>
      </SaveForm>
      {result ? <TestResultAlert result={result} /> : null}
    </Modal>
  )
}

export function WebhookEvents({ eventTypes }: { eventTypes: readonly string[] }) {
  const { t } = useTranslation()
  if (eventTypes.length === 0) {
    return <Text size="sm">{t(($) => $.settings.webhooks.allEvents)}</Text>
  }
  // Keep the scroll area next in the tab order. Fixed positioning lets it escape the grid cell.
  return (
    <HoverCard
      withinPortal={false}
      floatingStrategy="fixed"
      width="min(20rem, calc(100vw - 2rem))"
      events={{ touch: true }}
      interactive
    >
      <HoverCard.Target>
        <Badge
          component="button"
          type="button"
          variant="light"
          color="gray"
          rightSection={<IconInfoCircle size={12} aria-hidden />}
        >
          {t(($) => $.settings.webhooks.eventsCount, { count: eventTypes.length })}
        </Badge>
      </HoverCard.Target>
      <HoverCard.Dropdown>
        <ScrollArea.Autosize mah="50dvh" viewportProps={{ tabIndex: 0 }}>
          <Stack gap={4} fz="sm">
            {eventTypes.map((action) => (
              <EventActionName key={action} action={action} />
            ))}
          </Stack>
        </ScrollArea.Autosize>
      </HoverCard.Dropdown>
    </HoverCard>
  )
}

// WebhooksTable lists the endpoints: the route's search holds the page and the search text, and
// its loader loads the list.
function WebhooksTable({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const search = listRoute.useSearch()
  const pageNavigate = listRoute.useNavigate()
  const webhookDetail = (record: { id: string }) =>
    linkOptions({ to: webhookRoute.to, params: { workspaceId, webhookId: record.id } })
  // Whether the Audit log is offered for the rows' History: asked once the list has rows.
  const list = webhooksListQuery(workspaceId, search)
  const endpoints = useSuspenseQuery(list).data
  const historyOffered = useAuditLogOffered(workspaceId, endpoints.items.length > 0)

  return (
    <PagedTable
      onPageChange={(next) => void pageNavigate({ search: withPage(next) })}
      options={list}
      search={search}
      searchField={<DataGrid.GlobalFilter placeholder={t(($) => $.table.searchUrl)} />}
      loadErrorTitle={t(($) => $.settings.webhooks.loadError)}
      collection={t(($) => $.settings.nav.webhooks)}
      empty={{ title: t(($) => $.settings.webhooks.empty) }}
      rowClick={{ link: webhookDetail }}
      columns={[
        {
          accessorKey: 'url',
          header: t(($) => $.settings.webhooks.urlColumn),
          cell: ({ row: { original: record } }) => (
            <RowLink link={webhookDetail(record)}>{record.url}</RowLink>
          ),
        },
        {
          accessorKey: 'eventTypes',
          header: t(($) => $.settings.webhooks.eventsLabel),
          cell: ({ row: { original: record } }) => <WebhookEvents eventTypes={record.eventTypes} />,
        },
        {
          accessorKey: 'enabled',
          header: t(($) => $.settings.webhooks.statusColumn),
          cell: ({ row: { original: record } }) => <WebhookStatus record={record} />,
        },
        {
          id: 'actions',
          header: '',
          meta: { type: 'actions' },
          cell: ({ row: { original: record } }) => (
            <WebhookActions workspaceId={workspaceId} record={record} history={historyOffered} />
          ),
        },
      ]}
    />
  )
}

// The row keeps Send test event in its menu. The endpoint page puts it beside the menu.
export function WebhookActions({
  workspaceId,
  record,
  history,
  onPage = false,
  onDeleted,
}: {
  workspaceId: string
  record: SiteWebhookEndpointResource
  history: boolean
  onPage?: boolean
  onDeleted?: () => Promise<void>
}) {
  const { t } = useTranslation()
  const [testing, setTesting] = useState(false)
  const sendTest = t(($) => $.settings.webhooks.sendTest)
  const openTest = () => setTesting(true)
  const confirm = useConfirmation()
  const path = { workspaceId, id: record.id }

  const updateMutation = useResourceMutation({
    mutation: siteWebhooksUpdateMutation(),
    errorTitle: t(($) => $.settings.webhooks.saveError),
  })
  const deleteEndpoint = useDeleteResource({
    mutation: siteWebhooksDeleteMutation(),
    workspaceId,
    errorTitle: t(($) => $.settings.webhooks.deleteError),
    title: t(($) => $.settings.webhooks.deleteConfirmTitle),
    consequence: t(($) => $.settings.webhooks.deleteConfirmDescription),
    onDone: async () => {
      await onDeleted?.()
    },
  })
  const regenerateMutation = useResourceMutation({
    mutation: siteWebhooksRegenerateSecretMutation(),
    successMessage: t(($) => $.settings.webhooks.regenerated),
    errorTitle: t(($) => $.settings.webhooks.regenerateError),
  })

  const items = (
    <>
      {history ? (
        <HistoryMenuItem
          workspaceId={workspaceId}
          targetType={AUDIT_TARGET_WEBHOOK_ENDPOINT}
          targetId={record.id}
        />
      ) : null}
      {onPage ? null : (
        <Menu.Item leftSection={<IconSend size={16} />} onClick={openTest}>
          {sendTest}
        </Menu.Item>
      )}
      {/* Turning an endpoint on or off writes that alone, and the last write wins (ADR 0205). */}
      <Menu.Item
        leftSection={<IconPower size={16} />}
        onClick={() => updateMutation.mutate({ path, body: { enabled: !record.enabled } })}
      >
        {record.enabled
          ? t(($) => $.settings.webhooks.disable)
          : t(($) => $.settings.webhooks.enable)}
      </Menu.Item>
      <Menu.Divider />
      <Menu.Item
        leftSection={<IconKey size={16} />}
        onClick={() =>
          confirm({
            title: t(($) => $.settings.webhooks.regenerateConfirmTitle),
            description: t(($) => $.settings.webhooks.regenerateConfirmBody),
            confirmLabel: t(($) => $.settings.webhooks.regenerate),
            onConfirm: () => regenerateMutation.mutate({ path }),
          })
        }
      >
        {t(($) => $.settings.webhooks.regenerate)}
      </Menu.Item>
      <Menu.Item
        leftSection={<IconTrash size={16} />}
        onClick={() => deleteEndpoint(record.id, record.url)}
      >
        {t(($) => $.settings.webhooks.delete)}
      </Menu.Item>
    </>
  )

  return (
    <>
      {onPage ? (
        <Button.Group>
          <Button
            {...headerControl}
            leftSection={<IconSend size={14} aria-hidden />}
            onClick={openTest}
          >
            {sendTest}
          </Button>
          <ResourceActionsChevron label={t(($) => $.settings.webhooks.actions)}>
            {items}
          </ResourceActionsChevron>
        </Button.Group>
      ) : (
        <RowActionsMenu>{items}</RowActionsMenu>
      )}
      <TestEventModal
        workspaceId={workspaceId}
        id={testing ? record.id : null}
        onClose={() => setTesting(false)}
      />
    </>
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

  return (
    <Stack>
      <QueryBoundary
        fallback={<TableSkeleton />}
        errorTitle={t(($) => $.settings.webhooks.loadError)}
      >
        <WebhooksTable workspaceId={workspaceId} />
      </QueryBoundary>

      <Modal
        opened={createOpened}
        onClose={closeCreate}
        title={t(($) => $.settings.webhooks.create)}
      >
        <WebhookCreate workspaceId={workspaceId} onDone={closeCreate} />
      </Modal>
    </Stack>
  )
}

// The form always names its events (none is every customer event); a new endpoint starts enabled.
const webhookCreate = zCreateWebhookInput.pick({ url: true, eventTypes: true }).required()
type WebhookValues = Required<Pick<CreateWebhookInput, 'url' | 'eventTypes'>>
const blankWebhook: WebhookValues = { url: '', eventTypes: [] }

// WebhookCreate adds an endpoint, its URL sent as typed: the server trims it (ADR 0206).
function WebhookCreate({ workspaceId, onDone }: { workspaceId: string; onDone: () => void }) {
  const { t } = useTranslation()
  const eventGroups = useEventActionGroups()
  const form = useAppForm({
    defaultValues: blankWebhook,
    validators: {
      onDynamic: webhookCreate,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useResourceMutation({
    mutation: siteWebhooksCreateMutation(),
    errorTitle: t(($) => $.settings.webhooks.createError),
    form,
    onDone,
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: WebhookValues) {
    await mutation.mutateAsync({ path: { workspaceId }, body })
  }

  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack>
        <form.AppField name="url">
          {(field) => (
            <field.TextField
              label={t(($) => $.settings.webhooks.urlLabel)}
              placeholder="https://example.com/hook"
              withAsterisk
              data-autofocus
            />
          )}
        </form.AppField>
        <form.AppField name="eventTypes">
          {(field) => (
            <field.MultiSelectField
              label={t(($) => $.settings.webhooks.eventsLabel)}
              description={t(($) => $.settings.webhooks.eventsHint)}
              data={eventGroups(EVENT_OPTIONS)}
              renderOption={({ option }) => <EventActionOption action={option.value} />}
              searchable
              filter={labelledActionFilter}
            />
          )}
        </form.AppField>
        <Button type="submit" loading={mutation.isPending}>
          {t(($) => $.settings.webhooks.create)}
        </Button>
      </Stack>
    </SaveForm>
  )
}

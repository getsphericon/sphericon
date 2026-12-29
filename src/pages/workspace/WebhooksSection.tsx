import {
  Alert,
  Autocomplete,
  Badge,
  Button,
  Code,
  Group,
  HoverCard,
  Menu,
  Modal,
  ScrollArea,
  Stack,
  TagsInput,
  Text,
} from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import { useDisclosure } from '@mantine/hooks'
import {
  IconInfoCircle,
  IconKey,
  IconPencil,
  IconPower,
  IconSend,
  IconTrash,
} from '@tabler/icons-react'
import { useSuspenseQueries, useSuspenseQuery } from '@tanstack/react-query'
import { linkOptions } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { ActionName, ActionOption } from '../../components/ActionName.tsx'
import { CopyTextButton } from '../../components/CopyTextButton.tsx'
import { Icon } from '../../components/Icon.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { EmptyAddLink } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { ResourceActionsChevron } from '../../components/ResourceActionsChevron.tsx'
import { RoutedDialog } from '../../components/RoutedDialog.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { RowLink } from '../../components/RowLink.tsx'
import { BlockSkeleton, TableSkeleton } from '../../components/Skeletons.tsx'
import { StatusIndicator } from '../../components/StatusIndicator.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { useBoundField } from '../../forms/useBoundField.ts'
import {
  CreateWebhookInput as zCreateWebhookInput,
  TestWebhookInput as zTestWebhookInput,
} from '../../generated/site-orval/forms.ts'
import {
  ChannelStateChannel,
  InstanceActivityAction,
  SystemEventAction,
  WebhookOperationalAction,
} from '../../generated/site-orval/models.ts'
import type {
  SiteWebhookEndpointResource,
  WebhookFailure,
  WebhookEventSelection,
  WebhookEventSelectionInput,
  WebhookTestResult,
} from '../../generated/site-orval/models.ts'
import { getSiteEventsActionsSuspenseQueryOptions } from '../../generated/site-orval/site-events/site-events.ts'
import {
  useSiteWebhooksTest,
  useSiteWebhooksUpdate,
  useSiteWebhooksDelete,
  useSiteWebhookSecretRotationsCreate,
  useSiteWebhooksCreate,
  getSiteWebhooksListSuspenseQueryOptions,
} from '../../generated/site-orval/site-webhooks/site-webhooks.ts'
import { useAuditLogOffered } from '../../hooks/useAuditLogOffered.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import {
  codeGroups,
  useEventActionLabel,
  useEventActionGroups,
} from '../../hooks/useEventActionLabel.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as listRoute } from '../../routes/workspaces/$workspaceId/settings/webhooks.tsx'
import { Route as newRoute } from '../../routes/workspaces/$workspaceId/settings/webhooks/new.tsx'
import { Route as webhookRoute } from '../../routes/workspaces/$workspaceId/settings/webhooks_/$webhookId.tsx'
import { withPage } from '../../searchSchemas.ts'
import { actionFilter } from '../../utils/actionFilter.ts'
import { AUDIT_TARGET_WEBHOOK_ENDPOINT } from '../../utils/auditFilter.ts'
import { formatList } from '../../utils/list.ts'
import { webhooksListParams } from '../../utils/listParams.ts'
import { can } from '../../utils/permissions.ts'
import { isSystemEvent, permitsSystemEvent } from '../../utils/systemEvents.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import { HistoryMenuItem } from './AuditLogSection.tsx'
import { useDeliveryErrorCheck, useDeliveryErrorText } from './useDeliveryErrorText.ts'
import { ExcludedTokensField } from './WebhookExcludedTokens.tsx'

function useWebhookOptions(workspaceId: string) {
  const auditOffered = useAuditLogOffered(workspaceId)
  const [{ data: workspace }, { data: recorded }] = useSuspenseQueries({
    queries: [workspaceOptions(workspaceId), getSiteEventsActionsSuspenseQueryOptions(workspaceId)],
  })
  const suppressionsOffered = can(workspace, 'suppressions:manage')
  const groups = useEventActionGroups()
  const customerActions = recorded.actions.filter(
    (action) => eventSelection(action).kind === 'customer',
  )
  return codeGroups(
    groups([
      ...Object.values(SystemEventAction),
      ...customerActions,
      ...Object.values(InstanceActivityAction),
      ...Object.values(WebhookOperationalAction).filter((action) => {
        if (action === WebhookOperationalAction.auditentry) {
          return auditOffered
        }
        if (
          action === WebhookOperationalAction.suppressionadded ||
          action === WebhookOperationalAction.suppressionlifted
        ) {
          return suppressionsOffered
        }
        return true
      }),
    ]),
  ).flatMap(({ group, items }) => {
    const values = items.flatMap((action) => {
      if (!isSystemEvent(action)) {
        return [action]
      }
      const anyChannel = permitsSystemEvent(action, 'webhook')
      const channels = Object.values(ChannelStateChannel).filter((channel) =>
        permitsSystemEvent(action, 'webhook', [channel]),
      )
      return [
        ...(anyChannel ? [action] : []),
        ...(!anyChannel || channels.length > 1
          ? channels.map((channel) => selectionKey({ kind: 'system', action, channels: [channel] }))
          : []),
      ]
    })
    return values.length > 0 ? [{ group, items: values }] : []
  })
}

function useWebhookOptionLabel() {
  const { t } = useTranslation()
  const labelOf = useEventActionLabel()
  return (value: string) => {
    const selection = eventSelection(value)
    const label = labelOf(selection.action)
    if (selection.kind === 'system' && selection.channels?.length) {
      const channels = selection.channels.map((channel) => t(($) => $.eventActionGroups[channel]))
      return `${label} (${formatList(channels)})`
    }
    return label
  }
}

function selectionKey(selection: WebhookEventSelection) {
  return selection.kind === 'system' && selection.channels?.length
    ? `${selection.action}:${selection.channels.join(',')}`
    : selection.action
}

function eventSelection(value: string): WebhookEventSelectionInput {
  const delimiter = value.indexOf(':')
  const action = delimiter < 0 ? value : value.slice(0, delimiter)
  if (isSystemEvent(action)) {
    if (delimiter < 0) {
      return { kind: 'system', action }
    }
    const requested = value.slice(delimiter + 1).split(',')
    const channels = Object.values(ChannelStateChannel).filter((channel) =>
      requested.includes(channel),
    )
    if (channels.length === requested.length) {
      return { kind: 'system', action, channels }
    }
  }
  const activity = Object.values(InstanceActivityAction).find((item) => item === value)
  if (activity) {
    return { kind: 'instanceActivity', action: activity }
  }
  const operational = Object.values(WebhookOperationalAction).find((item) => item === value)
  return operational
    ? { kind: 'operational', action: operational }
    : { kind: 'customer', action: value }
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

// WebhookStatus is the one status of an endpoint: Disabled wins over Failing, Failing over Paused,
// and the reason, the time it was turned off, the failing deliveries and the pause of the receiver
// open in its popover.
export function WebhookStatus({ record }: { record: SiteWebhookEndpointResource }) {
  const { t } = useTranslation()
  const { formatDateTime, formatZonedDateTime } = useFormat()
  const failureSummary = useFailureSummary()
  const errorCheck = useDeliveryErrorCheck()
  const failure = record.failure ? failureSummary(record.failure) : null
  const check = record.failure ? errorCheck(record.failure.kind) : null
  const pause = record.pausedUntil
    ? t(($) => $.settings.webhooks.pauseDetail, { time: formatZonedDateTime(record.pausedUntil) })
    : null

  if (!record.enabled) {
    const reason = record.disabledReason
      ? {
          owner: t(($) => $.settings.webhooks.disabledOwner),
          gone: t(($) => $.settings.webhooks.disabledGone),
          persistent_failure: t(($) => $.settings.webhooks.disabledPersistentFailure),
        }[record.disabledReason]
      : null
    return (
      <StatusIndicator
        type="stopped"
        details={[
          reason && record.disabledAt ? `${reason} (${formatDateTime(record.disabledAt)})` : reason,
          failure,
          check,
        ]}
      >
        {t(($) => $.settings.webhooks.disabled)}
      </StatusIndicator>
    )
  }
  if (failure !== null) {
    return (
      <StatusIndicator type="error" details={[failure, check, pause]}>
        {t(($) => $.settings.webhooks.failing)}
      </StatusIndicator>
    )
  }
  if (pause !== null) {
    return (
      <StatusIndicator type="pending" details={[pause]}>
        {t(($) => $.settings.webhooks.paused)}
      </StatusIndicator>
    )
  }
  return <StatusIndicator type="success">{t(($) => $.settings.webhooks.enabled)}</StatusIndicator>
}

type TestEventValues = z.input<typeof zTestWebhookInput>

function TestResultAlert({ result }: { result: WebhookTestResult }) {
  const { t } = useTranslation()
  const errorText = useDeliveryErrorText()
  const errorCheck = useDeliveryErrorCheck()
  if (result.delivered) {
    return (
      <Alert color="teal" mt="md">
        {t(($) => $.settings.webhooks.testDelivered, { status: result.status ?? 0 })}
      </Alert>
    )
  }
  const kind = result.kind ?? 'network'
  const reason = errorText(kind, result.status)
  const check = errorCheck(kind)
  return (
    <Alert color="red" mt="md">
      <Text size="sm">{t(($) => $.settings.webhooks.testFailed, { reason })}</Text>
      {check === null ? null : <Text size="sm">{check}</Text>}
    </Alert>
  )
}

function sampleSelection(selection: WebhookEventSelection | undefined): WebhookEventSelectionInput {
  if (!selection) {
    return { kind: 'system', action: SystemEventAction.contactcreated }
  }
  const channel = selection.kind === 'system' ? selection.channels?.[0] : undefined
  return selection.kind === 'system' && channel !== undefined
    ? { ...selection, channels: [channel] }
    : selection
}

// The test event's own small form (ADR 0203): the event type a sample is sent for, the first one
// to start with. A refusal of it shows under it, and one that names no field is the toast; what
// the receiver answered is the result under the form.
function TestEventModal({
  workspaceId,
  id,
  initialAction,
  onClose,
}: {
  workspaceId: string
  id: string
  initialAction: WebhookEventSelectionInput
  onClose: () => void
}) {
  const { t } = useTranslation()
  return (
    <Modal opened onClose={onClose} title={t(($) => $.settings.webhooks.sendTestTitle)}>
      <QueryBoundary
        fallback={<BlockSkeleton />}
        errorTitle={t(($) => $.settings.webhooks.loadError)}
      >
        <TestEventForm workspaceId={workspaceId} id={id} initialAction={initialAction} />
      </QueryBoundary>
    </Modal>
  )
}

function TestEventForm({
  workspaceId,
  id,
  initialAction,
}: {
  workspaceId: string
  id: string
  initialAction: WebhookEventSelectionInput
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const options = useWebhookOptions(workspaceId)
  const [result, setResult] = useState<WebhookTestResult | null>(null)
  const start: TestEventValues = { eventType: initialAction }
  const form = useAppForm({
    defaultValues: start,
    validators: {
      onDynamic: zTestWebhookInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, send(value)),
    },
  })
  const testMutation = useSiteWebhooksTest({
    mutation: {
      onSuccess: (data) => setResult(data),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.webhooks.testError),
          form,
        ),
    },
  })

  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function send(value: TestEventValues) {
    await testMutation.mutateAsync({ workspaceId, webhookId: id, data: value })
  }

  return (
    <>
      <SaveForm form={form} pending={testMutation.isPending} savesNothing>
        <Stack gap="sm">
          <Text variant="description" size="sm" c="dimmed">
            {t(($) => $.settings.webhooks.sendTestHint)}
          </Text>
          <form.AppField name="eventType">
            {() => <WebhookTestSelection options={options} />}
          </form.AppField>
          <form.Subscribe selector={(state) => state.values.eventType.action}>
            {(action) => (
              <Button
                type="submit"
                loading={testMutation.isPending}
                disabled={action.trim() === ''}
              >
                {t(($) => $.settings.webhooks.sendTestSubmit)}
              </Button>
            )}
          </form.Subscribe>
        </Stack>
      </SaveForm>
      {result ? <TestResultAlert result={result} /> : null}
    </>
  )
}

type WebhookOptions = ReturnType<typeof useWebhookOptions>

function WebhookTestSelection({ options }: { options: WebhookOptions }) {
  const { t } = useTranslation()
  const { field, error } = useBoundField<WebhookEventSelectionInput>()
  const labelOf = useWebhookOptionLabel()
  return (
    <Autocomplete
      name={field.name}
      label={t(($) => $.settings.webhooks.testEventLabel)}
      data={options}
      value={selectionKey(field.state.value)}
      error={error}
      renderOption={({ option }) => (
        <ActionOption action={option.value} label={labelOf(option.value)} />
      )}
      filter={actionFilter((option) => labelOf(option.value))}
      onChange={(value) => field.handleChange(eventSelection(value))}
    />
  )
}

export function WebhookEvents({ eventTypes }: { eventTypes: readonly WebhookEventSelection[] }) {
  const { t } = useTranslation()
  const labelOf = useWebhookOptionLabel()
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
          rightSection={<Icon icon={IconInfoCircle} size={12} />}
        >
          {t(($) => $.settings.webhooks.eventsCount, { count: eventTypes.length })}
        </Badge>
      </HoverCard.Target>
      <HoverCard.Dropdown>
        <ScrollArea.Autosize mah="50dvh" viewportProps={{ tabIndex: 0 }}>
          <Stack gap={4} fz="sm">
            {eventTypes
              .map((selection) => selectionKey(selection))
              .map((key) => (
                <ActionName key={key} action={key} label={labelOf(key)} />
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
  const list = getSiteWebhooksListSuspenseQueryOptions(workspaceId, webhooksListParams(search))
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
      empty={{
        title: t(($) => $.settings.webhooks.empty),
        // Whoever sees the table may add: the page renders it for no one else.
        action: (
          <EmptyAddLink
            label={t(($) => $.settings.webhooks.create)}
            to={newRoute.to}
            params={{ workspaceId }}
            search
          />
        ),
      }}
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
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { formatZonedDateTime } = useFormat()
  const [testing, { open: openTest, close: closeTest }] = useDisclosure(false)
  const [editing, { open: openEdit, close: closeEdit }] = useDisclosure(false)
  const sendTest = t(($) => $.settings.webhooks.sendTest)
  const confirm = useConfirmation()
  const path = { workspaceId, webhookId: record.id }

  const updateMutation = useSiteWebhooksUpdate({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.webhooks.saveError),
        ),
    },
  })
  const deleteEndpointMutation = useSiteWebhooksDelete({
    mutation: {
      onSuccess: async () => {
        await onDeleted?.()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.webhooks.deleteError),
        ),
    },
  })
  const deleteEndpoint = useDeleteResource({
    title: t(($) => $.settings.webhooks.deleteConfirmTitle),
    consequence: t(($) => $.settings.webhooks.deleteConfirmDescription),
    remove: (id) => deleteEndpointMutation.mutate({ workspaceId, webhookId: id }),
  })
  // The new secret is shown once, in a dialog that names when the previous one stops signing.
  const rotateMutation = useSiteWebhookSecretRotationsCreate({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.webhooks.rotateError),
        ),
    },
  })
  const rotation = rotateMutation.data

  const items = (
    <>
      {history ? (
        <HistoryMenuItem
          workspaceId={workspaceId}
          targetType={AUDIT_TARGET_WEBHOOK_ENDPOINT}
          targetId={record.id}
        />
      ) : null}
      <Menu.Item leftSection={<Icon icon={IconPencil} />} onClick={openEdit}>
        {t(($) => $.settings.webhooks.edit)}
      </Menu.Item>
      {onPage ? null : (
        <Menu.Item leftSection={<Icon icon={IconSend} />} onClick={openTest}>
          {sendTest}
        </Menu.Item>
      )}
      {/* Turning an endpoint on or off writes that alone, and the last write wins (ADR 0205). */}
      <Menu.Item
        leftSection={<Icon icon={IconPower} />}
        onClick={() => updateMutation.mutate({ ...path, data: { enabled: !record.enabled } })}
      >
        {record.enabled
          ? t(($) => $.settings.webhooks.disable)
          : t(($) => $.settings.webhooks.enable)}
      </Menu.Item>
      <Menu.Divider />
      <Menu.Item
        leftSection={<Icon icon={IconKey} />}
        onClick={() =>
          confirm({
            title: t(($) => $.settings.webhooks.rotateConfirmTitle),
            name: record.url,
            description: t(($) => $.settings.webhooks.rotateConfirmBody),
            confirmLabel: t(($) => $.settings.webhooks.rotate),
            onConfirm: () => rotateMutation.mutate(path),
          })
        }
      >
        {t(($) => $.settings.webhooks.rotate)}
      </Menu.Item>
      <Menu.Item
        leftSection={<Icon icon={IconTrash} />}
        onClick={() => deleteEndpoint(record.id, { typedName: record.url })}
      >
        {t(($) => $.settings.webhooks.delete)}
      </Menu.Item>
    </>
  )

  return (
    <>
      {onPage ? (
        <Button.Group>
          <Button variant="default" onClick={openTest}>
            {sendTest}
          </Button>
          <ResourceActionsChevron label={t(($) => $.settings.webhooks.actions)}>
            {items}
          </ResourceActionsChevron>
        </Button.Group>
      ) : (
        <RowActionsMenu>{items}</RowActionsMenu>
      )}
      <Modal opened={editing} onClose={closeEdit} title={t(($) => $.settings.webhooks.edit)}>
        {editing ? (
          <WebhookForm workspaceId={workspaceId} record={record} onDone={closeEdit} />
        ) : null}
      </Modal>
      <Modal
        opened={rotation !== undefined}
        onClose={rotateMutation.reset}
        title={t(($) => $.settings.webhooks.rotatedTitle)}
      >
        {rotation ? (
          <Stack>
            <Text>{t(($) => $.settings.webhooks.rotatedBody)}</Text>
            <Group gap="xs">
              <Code>{rotation.webhook.secret}</Code>
              <CopyTextButton
                value={rotation.webhook.secret}
                size="compact-sm"
                label={t(($) => $.settings.webhooks.copySecret)}
              />
            </Group>
            <Text size="sm" c="dimmed">
              {t(($) => $.settings.webhooks.rotatedUntil, {
                time: formatZonedDateTime(rotation.previousSecretExpiresAt),
              })}
            </Text>
          </Stack>
        ) : null}
      </Modal>
      {testing ? (
        <TestEventModal
          workspaceId={workspaceId}
          id={record.id}
          initialAction={sampleSelection(record.eventTypes[0])}
          onClose={closeTest}
        />
      ) : null}
    </>
  )
}

export function WebhooksSection({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()

  return (
    <Stack>
      <QueryBoundary
        fallback={<TableSkeleton />}
        errorTitle={t(($) => $.settings.webhooks.loadError)}
      >
        <WebhooksTable workspaceId={workspaceId} />
      </QueryBoundary>
    </Stack>
  )
}

// NewWebhookModal is the form of a new endpoint over the list, at an address of its own
// (ADR 0348).
export function NewWebhookModal() {
  const { t } = useTranslation()
  const { workspaceId } = newRoute.useParams()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  return (
    <RoutedDialog
      list={listRoute.to}
      title={t(($) => $.settings.webhooks.create)}
      allowed={can(workspace, 'webhooks:manage')}
    >
      {(close) => <WebhookForm workspaceId={workspaceId} onDone={() => close({ replace: true })} />}
    </RoutedDialog>
  )
}

// The form always names its events (none is every customer event) and the API tokens it leaves out; a
// new endpoint starts enabled.
const webhookCreate = zCreateWebhookInput
  .pick({ url: true, eventTypes: true, excludedApiTokenIds: true })
  .required()
type WebhookValues = z.input<typeof webhookCreate>
const blankWebhook: WebhookValues = { url: '', eventTypes: [], excludedApiTokenIds: [] }

// WebhookForm adds or edits an endpoint, its URL sent as typed: the server trims it (ADR 0206).
function WebhookForm(props: Parameters<typeof LoadedWebhookForm>[0]) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.settings.webhooks.loadError)}
    >
      <LoadedWebhookForm {...props} />
    </QueryBoundary>
  )
}

function LoadedWebhookForm({
  workspaceId,
  record,
  onDone,
}: {
  workspaceId: string
  record?: SiteWebhookEndpointResource
  onDone: () => void
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const options = useWebhookOptions(workspaceId)
  const form = useAppForm({
    defaultValues: record
      ? {
          url: record.url,
          eventTypes: record.eventTypes,
          excludedApiTokenIds: record.excludedApiTokenIds,
        }
      : blankWebhook,
    validators: {
      onDynamic: webhookCreate,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteWebhooksCreate({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.webhooks.createError),
          form,
        ),
    },
  })
  const update = useSiteWebhooksUpdate({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.webhooks.saveError),
          form,
        ),
    },
  })
  const pending = mutation.isPending || update.isPending
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(values: WebhookValues) {
    // Not run once the form is gone (docs/architecture/frontend.md, "A routed dialog").
    if (record) {
      await update.mutateAsync(
        { workspaceId, webhookId: record.id, data: values },
        { onSuccess: onDone },
      )
    } else {
      await mutation.mutateAsync({ workspaceId, data: values }, { onSuccess: onDone })
    }
  }

  return (
    <SaveForm form={form} pending={pending}>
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
          {() => <WebhookSelections options={options} />}
        </form.AppField>
        <form.AppField name="excludedApiTokenIds">
          {() => <ExcludedTokensField workspaceId={workspaceId} />}
        </form.AppField>
        <Button type="submit" loading={pending}>
          {record ? t(($) => $.actions.save) : t(($) => $.settings.webhooks.create)}
        </Button>
      </Stack>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={pending} />
      </form.AppForm>
    </SaveForm>
  )
}

function WebhookSelections({ options }: { options: WebhookOptions }) {
  const { t } = useTranslation()
  const { field, error } = useBoundField<WebhookEventSelectionInput[]>()
  const labelOf = useWebhookOptionLabel()
  return (
    <TagsInput
      name={field.name}
      label={t(($) => $.settings.webhooks.eventsLabel)}
      description={t(($) => $.settings.webhooks.eventsHint)}
      splitChars={[]}
      data={options}
      value={field.state.value.map(selectionKey)}
      error={error}
      renderOption={({ option }) => (
        <ActionOption action={option.value} label={labelOf(option.value)} />
      )}
      filter={actionFilter((option) => labelOf(option.value))}
      onChange={(values) => field.handleChange(values.map((value) => eventSelection(value)))}
    />
  )
}

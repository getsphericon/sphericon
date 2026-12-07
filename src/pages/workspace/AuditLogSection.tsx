import {
  ActionIcon,
  Anchor,
  Badge,
  Box,
  Button,
  Code,
  DownloadTrigger,
  EmptyState,
  Group,
  Modal,
  SimpleGrid,
  Stack,
  Text,
  VisuallyHidden,
} from '@mantine/core'
import { DatePickerInput } from '@mantine/dates'
import type { DatesRangeValue } from '@mantine/dates'
import { useDisclosure } from '@mantine/hooks'
import { IconChevronDown, IconChevronRight, IconDownload, IconHistory } from '@tabler/icons-react'
import { useSelector } from '@tanstack/react-form'
import {
  hashKey,
  useQuery,
  useQueryClient,
  useSuspenseInfiniteQuery,
  useSuspenseQuery,
} from '@tanstack/react-query'
import { useLocation } from '@tanstack/react-router'
import { useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { ActionOption } from '../../components/ActionName.tsx'
import { AuditActionName } from '../../components/AuditActionName.tsx'
import { CredentialNote } from '../../components/CredentialNote.tsx'
import { DataTable } from '../../components/DataTable.tsx'
import { FilterSelect } from '../../components/FilterInputs.tsx'
import { LeaveDialog } from '../../components/LeaveDialog.tsx'
import { LoadMore } from '../../components/LoadMore.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { MenuItemLink } from '../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { ActiveTableFilters, ResetFiltersButton } from '../../components/TableFilters.tsx'
import { TableRefresh, TableToolbarAction } from '../../components/TableRefresh.tsx'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteAuditExportOptions,
  siteAuditFacetsOptions,
  siteAuditGetRetentionOptions,
  siteAuditListInfiniteOptions,
  siteAuditListOptions,
  siteAuditSetRetentionMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  AuditActor,
  AuditActorKind,
  AuditEntryResource,
  SiteAuditRetention,
} from '../../generated/site/types.gen.ts'
import {
  zAuditActorKind,
  zRetentionDays,
  zSiteAuditRetentionInput,
} from '../../generated/site/zod.gen.ts'
import { useAuditActionLabel } from '../../hooks/useAuditActionLabel.ts'
import { useAuditLogOffered } from '../../hooks/useAuditLogOffered.ts'
import { useFormat, useTimeZone } from '../../hooks/useFormat.ts'
import { useNotify } from '../../hooks/useNotify.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as auditLogRoute } from '../../routes/workspaces/$workspaceId/settings/audit-log.tsx'
import { labelledActionFilter } from '../../utils/actionFilter.ts'
import { hasErrorStatus } from '../../utils/apiErrors.ts'
import {
  actorValue,
  auditQuery,
  filterActorValue,
  filterChips,
  withAction,
  withActor,
  withPeriod,
  withValue,
} from '../../utils/auditFilter.ts'
import type { AuditChipField, AuditFilter } from '../../utils/auditFilter.ts'
import { boundsOf } from '../../utils/bounds.ts'
import { dayOf, daysBefore } from '../../utils/datetime.ts'
import { displayValue } from '../../utils/displayValue.ts'
import { suspenseInfinite } from '../../utils/suspenseInfinite.ts'

const PAGE_SIZE = 25
const RETENTION_DAYS = boundsOf(zRetentionDays)
// The API answers 402 without an Enterprise license and 403 to a plain member; in both
// cases the section is simply not offered.
const HIDDEN_STATUSES = [402, 403]

function isHidden(error: unknown) {
  return hasErrorStatus(error, HIDDEN_STATUSES)
}

// useActorLabel names an actor: the system as such, an API token by its name or its id,
// anyone else by the name snapshot of the entry.
function useActorLabel() {
  const { t } = useTranslation()
  return ({ kind, name, id }: AuditActor) => {
    if (kind === 'system') {
      return t(($) => $.settings.auditLog.actorSystem)
    }
    if (kind === 'api_token') {
      return name ?? t(($) => $.settings.auditLog.actorToken, { id: id ?? '' })
    }
    return name ?? id ?? ''
  }
}

interface FilterProps {
  filter: AuditFilter
  onFilterChange: (filter: AuditFilter) => void
}

// FilterValue is a value of an entry that narrows the log to the entries sharing it.
function FilterValue({
  next,
  onFilterChange,
  children,
}: {
  next: AuditFilter
  onFilterChange: (filter: AuditFilter) => void
  children: ReactNode
}) {
  return (
    <Anchor component="button" type="button" size="sm" onClick={() => onFilterChange(next)}>
      {children}
    </Anchor>
  )
}

function TargetLabel({ entry }: { entry: AuditEntryResource }) {
  const { type, name, id } = entry.target
  return (
    <>
      {type}
      {(name ?? id) ? ` ${name ?? `#${id}`}` : ''}
    </>
  )
}

// DiffValue shows one side of a changed field.
function DiffValue({ value }: { value: unknown }) {
  const { t } = useTranslation()
  const shown = displayValue(value)
  if (shown === undefined) {
    return (
      <Text span c="dimmed" size="sm">
        {t(($) => $.settings.auditLog.emptyValue)}
      </Text>
    )
  }
  return <Code>{shown}</Code>
}

function isChange(value: unknown): value is { from?: unknown; to?: unknown } {
  return typeof value === 'object' && value !== null && ('from' in value || 'to' in value)
}

// DiffView lists the changed fields. A field the schema marks sensitive is the bare string
// "changed": the log never holds its value, so only a marker is shown.
function DiffView({ diff }: { diff: Record<string, unknown> }) {
  const { t } = useTranslation()
  return (
    <Stack gap={4}>
      {Object.entries(diff).map(([field, value]) => (
        <Group key={field} gap="xs">
          <Text fw={600} size="sm">
            {field}
          </Text>
          {isChange(value) ? (
            <>
              <DiffValue value={value.from} />
              <Text span c="dimmed" size="sm">
                {'→'}
              </Text>
              <DiffValue value={value.to} />
            </>
          ) : (
            <Badge variant="light" color="yellow">
              {t(($) => $.settings.auditLog.changedMarker)}
            </Badge>
          )}
        </Group>
      ))}
    </Stack>
  )
}

// EntryDetails is what an expanded entry shows beneath it: the changed fields, and the request
// and client address it came from, each a value that narrows the log to its entries.
function EntryDetails({
  entry,
  diff,
  filter,
  onFilterChange,
}: FilterProps & { entry: AuditEntryResource; diff: Record<string, unknown> | null }) {
  const { t } = useTranslation()
  return (
    <Stack gap="xs">
      {diff ? <DiffView diff={diff} /> : null}
      <Group gap="lg">
        {entry.requestId ? (
          <Group gap={4}>
            <Text span c="dimmed" size="sm">
              {t(($) => $.settings.auditLog.requestId)}
            </Text>
            <FilterValue
              next={withValue(filter, 'requestId', entry.requestId)}
              onFilterChange={onFilterChange}
            >
              {entry.requestId}
            </FilterValue>
          </Group>
        ) : null}
        {entry.ip ? (
          <Group gap={4}>
            <Text span c="dimmed" size="sm">
              {t(($) => $.settings.auditLog.ip)}
            </Text>
            <FilterValue next={withValue(filter, 'ip', entry.ip)} onFilterChange={onFilterChange}>
              {entry.ip}
            </FilterValue>
          </Group>
        ) : null}
      </Group>
    </Stack>
  )
}

// The filter that narrows the log to an entry's target: its type, and its id when it has one.
function targetFilter(filter: AuditFilter, { type, id }: AuditEntryResource['target']) {
  return withValue(withValue(filter, 'targetType', type), 'targetId', id)
}

// entryDiff is the before/after of an entry's fields, null when it changed none.
function entryDiff(entry: AuditEntryResource) {
  return entry.diff && Object.keys(entry.diff).length > 0 ? entry.diff : null
}

// hasDetails is whether an entry has details to open under its row: a diff, a request, a client
// address.
function hasDetails(entry: AuditEntryResource) {
  return Boolean(entryDiff(entry) ?? entry.requestId ?? entry.ip)
}

function auditEntriesOptions(
  workspaceId: string,
  filter: AuditFilter,
  timeZone: string | undefined,
) {
  const options = {
    path: { workspaceId },
    query: { ...auditQuery(filter, timeZone), limit: PAGE_SIZE },
  }
  return suspenseInfinite(siteAuditListInfiniteOptions(options))
}

// AuditEntries is the log narrowed by the filter, read a page at a time: the first under the
// section's boundary, each next one beneath the rows already shown.
function AuditEntries({
  workspaceId,
  filter,
  onFilterChange,
}: FilterProps & { workspaceId: string }) {
  const { t } = useTranslation()
  const timeZone = useTimeZone()
  const query = useSuspenseInfiniteQuery({
    ...auditEntriesOptions(workspaceId, filter, timeZone),
    // The empty cursor is the log's start.
    initialPageParam: '',
    getNextPageParam: (page) => page.nextCursor ?? undefined,
  })
  const items = query.data.pages.flatMap((page) => page.items)
  const { formatDateTime } = useFormat()
  const actorLabel = useActorLabel()
  const [expanded, setExpanded] = useState<string[]>([])
  const renderDetails = ({ record }: { record: AuditEntryResource }) => (
    <EntryDetails
      entry={record}
      diff={entryDiff(record)}
      filter={filter}
      onFilterChange={onFilterChange}
    />
  )

  if (items.length === 0) {
    return (
      <EmptyState
        title={
          Object.keys(auditQuery(filter)).length > 0
            ? t(($) => $.settings.auditLog.noMatches)
            : t(($) => $.settings.auditLog.empty)
        }
      />
    )
  }

  return (
    <>
      {/* An entry with details opens them under its row, by a click on the row or its chevron,
          so the list stays scannable. Its actor and target narrow the log to their entries. */}
      <DataTable
        withTableBorder
        records={items}
        idAccessor="id"
        rowClick={{
          expand: {
            expandable: ({ record }) => hasDetails(record),
            allowMultiple: true,
            expanded: { recordIds: expanded, onRecordIdsChange: setExpanded },
            content: renderDetails,
          },
        }}
        columns={[
          {
            accessor: 'occurredAt',
            title: t(($) => $.settings.auditLog.time),
            render: (entry) => formatDateTime(entry.occurredAt),
          },
          {
            accessor: 'actor',
            title: t(($) => $.settings.auditLog.actor),
            render: (entry) => (
              <>
                <FilterValue
                  next={withActor(filter, actorValue(entry.actor))}
                  onFilterChange={onFilterChange}
                >
                  {actorLabel(entry.actor)}
                </FilterValue>
                {entry.credential ? <CredentialNote credential={entry.credential} /> : null}
              </>
            ),
          },
          {
            accessor: 'action',
            title: t(($) => $.settings.auditLog.action),
            render: (entry) => <AuditActionName action={entry.action} />,
          },
          {
            accessor: 'target',
            title: t(($) => $.settings.auditLog.target),
            render: (entry) => (
              <FilterValue
                next={targetFilter(filter, entry.target)}
                onFilterChange={onFilterChange}
              >
                <TargetLabel entry={entry} />
              </FilterValue>
            ),
          },
          {
            accessor: 'details',
            title: '',
            width: 40,
            render: (entry) => {
              if (!hasDetails(entry)) {
                return null
              }
              const open = expanded.includes(entry.id)
              return (
                <ActionIcon
                  variant="subtle"
                  color="gray"
                  aria-expanded={open}
                  aria-label={
                    open
                      ? t(($) => $.settings.auditLog.collapse)
                      : t(($) => $.settings.auditLog.expand)
                  }
                  onClick={() =>
                    setExpanded(
                      open ? expanded.filter((id) => id !== entry.id) : [...expanded, entry.id],
                    )
                  }
                >
                  {open ? <IconChevronDown size={16} /> : <IconChevronRight size={16} />}
                </ActionIcon>
              )
            },
          },
        ]}
      />
      <LoadMore
        query={query}
        label={t(($) => $.settings.auditLog.loadMore)}
        errorTitle={t(($) => $.settings.auditLog.loadError)}
      />
    </>
  )
}

// Export the same filtered entries shown in the grid.
function AuditExportAction({ workspaceId, filter }: { workspaceId: string; filter: AuditFilter }) {
  const { t } = useTranslation()
  const offered = useAuditLogOffered(workspaceId)
  const notify = useNotify()
  const queryClient = useQueryClient()
  const timeZone = useTimeZone()
  if (!offered) {
    return null
  }

  // A read, not a write: the CSV is fetched on the click and saved, and nothing stored changes.
  return (
    <DownloadTrigger
      data={async () =>
        queryClient.query({
          ...siteAuditExportOptions({ path: { workspaceId }, query: auditQuery(filter, timeZone) }),
          staleTime: 0,
          gcTime: 0,
        })
      }
      fileName={`audit-log-${workspaceId}.csv`}
      mimeType="text/csv"
      onError={() => {
        notify({ outcome: 'error', message: t(($) => $.settings.auditLog.exportError) })
      }}
    >
      {({ download, loading }) => (
        <TableToolbarAction
          label={t(($) => $.settings.auditLog.exportCsv)}
          icon={<IconDownload size={16} />}
          loading={loading}
          onClick={download}
        />
      )}
    </DownloadTrigger>
  )
}

// The retention window as the form holds it: its change's input, which the read is (ADR 0206). A
// blank input is null: no window, the log is kept forever.
type RetentionValues = z.input<typeof zSiteAuditRetentionInput>

// The form of the retention window, over the window as read. A Save the server accepts closes the
// modal.
function RetentionForm({
  workspaceId,
  retention,
  onClose,
}: {
  workspaceId: string
  retention: SiteAuditRetention
  onClose: () => void
}) {
  const { t } = useTranslation()
  const values: RetentionValues = retention
  const form = useAppForm({
    defaultValues: values,
    validators: { onChange: zSiteAuditRetentionInput },
    onSubmit: ({ value }) => save(value),
  })
  const mutation = useResourceMutation({
    mutation: siteAuditSetRetentionMutation(),
    successMessage: t(($) => $.settings.auditLog.retentionSaved),
    errorTitle: t(($) => $.settings.auditLog.retentionError),
    form,
    onDone: onClose,
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function save(value: RetentionValues) {
    mutation.mutate({ path: { workspaceId }, body: value })
  }
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <form.AppField name="retentionDays">
            {(field) => (
              <field.NumberField
                data-autofocus
                label={t(($) => $.settings.auditLog.retentionLabel)}
                description={t(($) => $.settings.auditLog.retentionDescription)}
                placeholder={t(($) => $.settings.auditLog.retentionPlaceholder)}
                min={RETENTION_DAYS.min}
                max={RETENTION_DAYS.max}
                allowDecimal={false}
                allowNegative={false}
                clampBehavior="none"
              />
            )}
          </form.AppField>
          <Group justify="flex-end">
            <Button variant="default" onClick={onClose}>
              {t(($) => $.actions.cancel)}
            </Button>
            <Button type="submit" loading={mutation.isPending}>
              {t(($) => $.actions.save)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      {/* A pending Save carries the changes: leaving then loses nothing. */}
      <LeaveDialog dirty={changed && !mutation.isPending} message={t(($) => $.leave.message)} />
    </>
  )
}

// RetentionControl is the Enterprise advanced-retention window for the log: the window as it
// stands, and its form in a modal to change it. It is mounted only with audit:configure and renders
// nothing without the license.
function RetentionControl({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure(false)
  const query = useQuery(siteAuditGetRetentionOptions({ path: { workspaceId } }))
  if (!query.isSuccess) {
    return null
  }
  const days = query.data.retentionDays

  return (
    <Group gap="xs">
      <Text size="sm" c="dimmed">
        {days === null
          ? t(($) => $.settings.auditLog.retentionForever)
          : t(($) => $.settings.auditLog.retentionKept, { count: days })}
      </Text>
      <Button variant="subtle" size="compact-sm" onClick={open}>
        {t(($) => $.settings.auditLog.retentionChange)}
      </Button>
      <Modal opened={opened} onClose={close} title={t(($) => $.settings.auditLog.retentionTitle)}>
        {opened && (
          <RetentionForm workspaceId={workspaceId} retention={query.data} onClose={close} />
        )}
      </Modal>
    </Group>
  )
}

function PeriodInput({
  range,
  onChange,
}: {
  range: DatesRangeValue<string>
  onChange: (next: DatesRangeValue<string>) => void
}) {
  const { t } = useTranslation()
  const timeZone = useTimeZone()
  // The User's today (ADR 0068), whose days the period is read in.
  const [today] = useState(() => dayOf(Date.now(), timeZone))

  return (
    <DatePickerInput
      size="xs"
      type="range"
      clearable
      valueFormat="L"
      // A label, not an aria-label: the button shows the period chosen (or "Any time"), and a name
      // set with aria-label that leaves that text out would differ from what a voice user reads.
      label={<VisuallyHidden>{t(($) => $.settings.auditLog.period)}</VisuallyHidden>}
      placeholder={t(($) => $.settings.auditLog.anyTime)}
      presets={[
        { value: [today, today], label: t(($) => $.settings.auditLog.today) },
        { value: [daysBefore(today, 6), today], label: t(($) => $.settings.auditLog.last7Days) },
        { value: [daysBefore(today, 29), today], label: t(($) => $.settings.auditLog.last30Days) },
      ]}
      value={range}
      onChange={onChange}
    />
  )
}

// withCurrent offers the values of the log, and the filter's own value even when the log no
// longer holds it, so a select never hides a filter that is applied.
function withCurrent<T extends string>(values: T[], current: T | undefined) {
  return current && !values.includes(current) ? [current, ...values] : values
}

// FilterChips shows the single-value filters no select offers (set by a link or by clicking a
// value in an entry), each removable.
function FilterChips({ filter, onFilterChange }: FilterProps) {
  const { t } = useTranslation()
  const chips = filterChips(filter)
  const labels: Record<AuditChipField, (value: string) => string> = {
    actorId: (value) => t(($) => $.settings.auditLog.chipActor, { value }),
    targetId: (value) => t(($) => $.settings.auditLog.chipTarget, { value }),
    ip: (value) => t(($) => $.settings.auditLog.chipIp, { value }),
    requestId: (value) => t(($) => $.settings.auditLog.chipRequest, { value }),
  }

  return (
    <ActiveTableFilters
      filters={chips.map(({ field, value }) => ({
        key: field,
        label: labels[field](value),
        onRemove: () => onFilterChange(withValue(filter, field, null)),
      }))}
    />
  )
}

// FilterBar narrows the log by period, actor, action and target type, choosing among the
// values that occur in the log; every change applies at once through the route's search, the
// single owner of the filter.
function FilterBar({ workspaceId, filter, onFilterChange }: FilterProps & { workspaceId: string }) {
  const { t } = useTranslation()
  const timeZone = useTimeZone()
  const hasQuery = useLocation({ select: (location) => Boolean(location.searchStr) })
  const [range, setRange] = useState<DatesRangeValue<string>>([
    filter.from ?? null,
    filter.to ?? null,
  ])
  const actorLabel = useActorLabel()
  const actionLabel = useAuditActionLabel()
  const facets = useSuspenseQuery(siteAuditFacetsOptions({ path: { workspaceId } })).data
  const kindLabels: Record<AuditActorKind, string> = {
    user: t(($) => $.settings.auditLog.kindUser),
    api_token: t(($) => $.settings.auditLog.kindApiToken),
    staff: t(($) => $.settings.auditLog.kindStaff),
    system: t(($) => $.settings.auditLog.kindSystem),
  }
  const current = filterActorValue(filter)
  const actors =
    current && filter.actorKind && !facets.actors.some((actor) => actorValue(actor) === current)
      ? [...facets.actors, { kind: filter.actorKind, id: filter.actorId ?? null, name: null }]
      : facets.actors
  const actorGroups = zAuditActorKind.options.flatMap((kind) => {
    const items = actors
      .filter((actor) => actor.kind === kind)
      .map((actor) => ({ value: actorValue(actor), label: actorLabel(actor) || kindLabels[kind] }))
    return items.length > 0 ? [{ group: kindLabels[kind], items }] : []
  })

  return (
    <Group gap="xs" align="flex-end">
      <SimpleGrid flex="1 1 40rem" cols={{ base: 1, sm: 2, lg: 4 }}>
        <PeriodInput
          range={range}
          onChange={(next) => {
            setRange(next)
            const period = withPeriod(filter, next)
            if (period) {
              onFilterChange(period)
            }
          }}
        />
        <FilterSelect
          searchable
          clearable
          aria-label={t(($) => $.settings.auditLog.actor)}
          placeholder={t(($) => $.settings.auditLog.anyActor)}
          data={actorGroups}
          value={current}
          onChange={(value) => onFilterChange(withActor(filter, value))}
        />
        <FilterSelect
          searchable
          clearable
          aria-label={t(($) => $.settings.auditLog.action)}
          placeholder={t(($) => $.settings.auditLog.anyAction)}
          data={withCurrent(facets.actions, filter.action).map((value) => ({
            value,
            label: actionLabel(value),
          }))}
          filter={labelledActionFilter}
          renderOption={({ option }) => <ActionOption action={option.value} label={option.label} />}
          value={filter.action ?? null}
          onChange={(value) => onFilterChange(withAction(filter, value))}
        />
        <FilterSelect
          searchable
          clearable
          aria-label={t(($) => $.settings.auditLog.targetType)}
          placeholder={t(($) => $.settings.auditLog.anyTarget)}
          data={withCurrent(facets.targetTypes, filter.targetType)}
          value={filter.targetType ?? null}
          onChange={(value) => onFilterChange(withValue(filter, 'targetType', value))}
        />
      </SimpleGrid>
      <Group gap="xs" flex="1 1 auto" miw={0} wrap="nowrap" justify="flex-end">
        <FilterChips filter={filter} onFilterChange={onFilterChange} />
        <ResetFiltersButton
          active={hasQuery || Boolean(range[0]) || Object.keys(auditQuery(filter)).length > 0}
          onClear={() => {
            setRange([null, null])
            onFilterChange({})
          }}
        />
        <AuditExportAction workspaceId={workspaceId} filter={filter} />
        <TableRefresh queryKey={auditEntriesOptions(workspaceId, filter, timeZone).queryKey} />
      </Group>
    </Group>
  )
}

// HistoryMenuItem is the row action that opens the Audit log pre-filtered to one object (an
// Integration or a Webhook endpoint). Its row renders it only where `useAuditLogOffered` holds.
export function HistoryMenuItem({
  workspaceId,
  targetType,
  targetId,
}: {
  workspaceId: string
  targetType: string
  targetId: string
}) {
  const { t } = useTranslation()
  return (
    <MenuItemLink
      leftSection={<IconHistory size={16} />}
      to={auditLogRoute.to}
      params={{ workspaceId }}
      search={{ targetType, targetId }}
    >
      {t(($) => $.settings.auditLog.viewHistory)}
    </MenuItemLink>
  )
}

// A stable default: a fresh `{}` per render would defeat memoisation of anything keyed on `filter`.
const NO_FILTER: AuditFilter = {}

// AuditLogSection is the Enterprise Audit log of the workspace: who changed what and
// when, newest first, narrowed by `filter`. It renders nothing without a license or when
// the API refuses the log; the retention control is offered only with `canConfigureRetention`
// (audit:configure).
export function AuditLogSection({
  workspaceId,
  filter = NO_FILTER,
  onFilterChange,
  canConfigureRetention,
}: {
  workspaceId: string
  filter?: AuditFilter
  onFilterChange: (filter: AuditFilter) => void
  canConfigureRetention: boolean
}) {
  const { t } = useTranslation()
  const probe = useQuery(siteAuditListOptions({ path: { workspaceId }, query: { limit: 1 } }))
  if (isHidden(probe.error)) {
    return null
  }

  return (
    <Box>
      <Stack>
        {canConfigureRetention ? <RetentionControl workspaceId={workspaceId} /> : null}
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.settings.auditLog.loadError)}
          renderError={(error) => (isHidden(error) ? null : undefined)}
        >
          <FilterBar
            key={JSON.stringify([filter.from, filter.to])}
            workspaceId={workspaceId}
            filter={filter}
            onFilterChange={onFilterChange}
          />
        </QueryBoundary>
        {/* It starts over when the filter changes, so a filter that failed does not stay on screen. */}
        <QueryBoundary
          key={hashKey([filter])}
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.settings.auditLog.loadError)}
          renderError={(error) => (isHidden(error) ? null : undefined)}
        >
          <AuditEntries workspaceId={workspaceId} filter={filter} onFilterChange={onFilterChange} />
        </QueryBoundary>
      </Stack>
    </Box>
  )
}

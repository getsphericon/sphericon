import { Anchor, Badge, Code, DownloadTrigger, Group, Stack, Text } from '@mantine/core'
import type { DataGridColumnDef } from '@mantine/data-grid'
import type { QueryKey, UseQueryOptions } from '@tanstack/react-query'
import { isEqual } from 'es-toolkit'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { AuditActorKind as zAuditActorKind } from '../generated/site-orval/forms.ts'
import type {
  AuditAction,
  AuditActor,
  AuditActorKind,
  AuditCredential,
  OrganizationAuditAction,
} from '../generated/site-orval/models.ts'
import { useAuditActionLabel } from '../hooks/useAuditActionLabel.ts'
import { useFormat } from '../hooks/useFormat.ts'
import { useNotify } from '../hooks/useNotify.ts'
import { labelledActionFilter } from '../utils/actionFilter.ts'
import {
  actorValue,
  auditQuery,
  filterActorValue,
  filterChips,
  withActor,
  withCurrent,
  withPeriod,
  withValue,
} from '../utils/auditFilter.ts'
import type { AuditChipField, LogFilter } from '../utils/auditFilter.ts'
import { displayValue } from '../utils/displayValue.ts'
import { ActionOption } from './ActionName.tsx'
import { AuditActionName } from './AuditActionName.tsx'
import { CredentialNote } from './CredentialNote.tsx'
import { PeriodChip } from './DateFilters.tsx'
import { SelectChip } from './FilterInputs.tsx'
import { PagedTable } from './PagedTable.tsx'
import { ActiveTableFilters } from './TableFilters.tsx'
import { TableToolbarAction } from './TableRefresh.tsx'

// What the table of an audit log, a Workspace's or an Organization's, shows of an entry.
interface LogEntry {
  occurredAt: string
  actor: AuditActor
  // Only an entry of a Workspace's log names the credential its actor acted with.
  credential?: AuditCredential | null
  action: string
  diff: Record<string, unknown> | null
}

interface LogPage {
  items: LogEntry[]
  page: number
  pageSize: number
  totalItems: number
}

type LogAction = AuditAction | OrganizationAuditAction

interface FilterProps<A extends LogAction> {
  filter: LogFilter<A>
  onFilterChange: (filter: LogFilter<A>) => void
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
    if (kind === 'organization_token') {
      return name ?? t(($) => $.settings.auditLog.actorOrganizationToken, { id: id ?? '' })
    }
    return name ?? id ?? ''
  }
}

// FilterValue is a value of an entry that narrows the log to the entries sharing it.
export function FilterValue<A extends LogAction>({
  next,
  onFilterChange,
  children,
}: {
  next: LogFilter<A>
  onFilterChange: (filter: LogFilter<A>) => void
  children: ReactNode
}) {
  return (
    <Anchor component="button" type="button" size="sm" onClick={() => onFilterChange(next)}>
      {children}
    </Anchor>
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

// DiffSides shows what a changed field holds: both sides of a change, the one value of a field that
// only says which object the entry is about, or the marker of a sensitive one.
function DiffSides({ value }: { value: unknown }) {
  const { t } = useTranslation()
  if (!isChange(value)) {
    return (
      <Badge variant="light" color="yellow">
        {t(($) => $.settings.auditLog.changedMarker)}
      </Badge>
    )
  }
  if (isEqual(value.from, value.to)) {
    return <DiffValue value={value.to} />
  }
  return (
    <>
      <DiffValue value={value.from} />
      <Text span c="dimmed" size="sm">
        {'→'}
      </Text>
      <DiffValue value={value.to} />
    </>
  )
}

// DiffView lists the changed fields. A field the schema marks sensitive is the bare string
// "changed": the log never holds its value, so only a marker is shown.
function DiffView({ diff }: { diff: Record<string, unknown> }) {
  return (
    <Stack gap={4}>
      {Object.entries(diff).map(([field, value]) => (
        <Group key={field} gap="xs">
          <Text variant="strong" size="sm">
            {field}
          </Text>
          <DiffSides value={value} />
        </Group>
      ))}
    </Stack>
  )
}

// entryDiff is the before/after of an entry's fields, null when it changed none.
function entryDiff(entry: LogEntry) {
  return entry.diff && Object.keys(entry.diff).length > 0 ? entry.diff : null
}

// AuditExportAction saves the CSV `load` reads, under `fileName`.
export function AuditExportAction({
  load,
  fileName,
}: {
  load: () => Promise<string>
  fileName: string
}) {
  const { t } = useTranslation()
  const notify = useNotify()

  // A read, not a write: the CSV is fetched on the click and saved, and nothing stored changes.
  return (
    <DownloadTrigger
      data={load}
      fileName={fileName}
      mimeType="text/csv"
      onError={() => {
        notify({ outcome: 'error', message: t(($) => $.settings.auditLog.exportError) })
      }}
    >
      {({ download, loading }) => (
        <TableToolbarAction
          label={t(($) => $.settings.auditLog.exportCsv)}
          loading={loading}
          onClick={download}
        />
      )}
    </DownloadTrigger>
  )
}

// FilterChips shows the single-value filters no select offers (set by a link or by clicking a
// value in an entry), each removable.
function FilterChips<A extends LogAction>({ filter, onFilterChange }: FilterProps<A>) {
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

// AuditFilterBar is the chips of the grid's toolbar: it narrows the log by period, actor and action, and by what
// a log adds as `children`, choosing among the values that occur in the log (`facets`); every change
// applies at once through the route's search, the single owner of the filter.
export function AuditFilterBar<A extends LogAction>({
  facets,
  filter,
  onFilterChange,
  withAction,
  children,
}: FilterProps<A> & {
  facets: { actors: AuditActor[]; actions: A[] }
  // The filter narrowed to the action of a select value, by the log's own actions.
  withAction: (value: string | null) => LogFilter<A>
  children?: ReactNode
}) {
  const { t } = useTranslation()
  const actorLabel = useActorLabel()
  const actionLabel = useAuditActionLabel()
  const kindLabels: Record<AuditActorKind, string> = {
    user: t(($) => $.settings.auditLog.kindUser),
    api_token: t(($) => $.settings.auditLog.kindApiToken),
    organization_token: t(($) => $.settings.auditLog.kindOrganizationToken),
    staff: t(($) => $.settings.auditLog.kindStaff),
    system: t(($) => $.settings.auditLog.kindSystem),
  }
  const current = filterActorValue(filter)
  const actors =
    current && filter.actorKind && !facets.actors.some((actor) => actorValue(actor) === current)
      ? [...facets.actors, { kind: filter.actorKind, id: filter.actorId ?? null, name: null }]
      : facets.actors
  const actorName = (actor: AuditActor) => actorLabel(actor) || kindLabels[actor.kind]
  const actorGroups = zAuditActorKind.options.flatMap((kind) => {
    const items = actors
      .filter((actor) => actor.kind === kind)
      .map((actor) => ({ value: actorValue(actor), label: actorName(actor) }))
    return items.length > 0 ? [{ group: kindLabels[kind], items }] : []
  })

  const picked = actors.find((actor) => actorValue(actor) === current)

  return (
    <>
      <PeriodChip
        label={t(($) => $.settings.auditLog.period)}
        from={filter.from ?? null}
        to={filter.to ?? null}
        onChange={(range) => onFilterChange(withPeriod(filter, range))}
      />
      <SelectChip
        label={t(($) => $.settings.auditLog.actor)}
        shown={picked ? actorName(picked) : null}
        placeholder={t(($) => $.settings.auditLog.anyActor)}
        data={actorGroups}
        value={current}
        onChange={(value) => onFilterChange(withActor(filter, value))}
      />
      <SelectChip
        label={t(($) => $.settings.auditLog.action)}
        shown={filter.action ? actionLabel(filter.action) : null}
        placeholder={t(($) => $.settings.auditLog.anyAction)}
        data={withCurrent(facets.actions, filter.action).map((value) => ({
          value,
          label: actionLabel(value),
        }))}
        filter={labelledActionFilter}
        renderOption={({ option }) => <ActionOption action={option.value} label={option.label} />}
        value={filter.action ?? null}
        onChange={(value) => onFilterChange(withAction(value))}
      />
      {children}
      <FilterChips filter={filter} onFilterChange={onFilterChange} />
      {Object.keys(auditQuery(filter)).length > 0 ? (
        <TableToolbarAction
          label={t(($) => $.table.clearFilters)}
          onClick={() => onFilterChange({})}
        />
      ) : null}
    </>
  )
}

// A stable default, as a fresh array per render would be a new prop.
const NO_COLUMNS: never[] = []

// AuditLogTable is an audit log narrowed by the filter: a numbered table with `filterBar` and
// `tableActions` in its toolbar. A filter or a page is a navigation, so the rows shown stay until the
// next ones are in.
export function AuditLogTable<
  A extends LogAction,
  TPage extends LogPage,
  TError,
  TKey extends QueryKey,
>({
  options,
  filter,
  onFilterChange,
  onPageChange,
  filterBar,
  tableActions,
  columns = NO_COLUMNS,
  details,
}: FilterProps<A> & {
  options: UseQueryOptions<TPage, TError, TPage, TKey>
  onPageChange: (page: number) => void
  filterBar: ReactNode
  tableActions: ReactNode
  // The columns a log adds after the time, the actor and the action.
  columns?: DataGridColumnDef<TPage['items'][number]>[]
  // What a log shows under an entry besides its changed fields, for the entries `has` it.
  details?: {
    has: (entry: TPage['items'][number]) => boolean
    content: (entry: TPage['items'][number]) => ReactNode
  }
}) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const actorLabel = useActorLabel()

  return (
    <PagedTable
      options={options}
      onPageChange={onPageChange}
      collection={t(($) => $.settings.nav.auditLog)}
      showToolbarTitle={false}
      loadErrorTitle={t(($) => $.settings.auditLog.loadError)}
      // An entry with details opens them under its row, by a click on the row or its chevron, so
      // the list stays scannable. Its actor and target narrow the log to their entries.
      rowClick={{
        expand: {
          canExpand: (entry) => Boolean(entryDiff(entry)) || Boolean(details?.has(entry)),
          content: (entry) => {
            const diff = entryDiff(entry)
            return (
              <Stack gap="xs">
                {diff ? <DiffView diff={diff} /> : null}
                {details?.content(entry)}
              </Stack>
            )
          },
        },
      }}
      empty={{
        title:
          Object.keys(auditQuery(filter)).length > 0
            ? t(($) => $.settings.auditLog.noMatches)
            : t(($) => $.settings.auditLog.empty),
      }}
      searchField={filterBar}
      tableActions={tableActions}
      columns={[
        {
          accessorKey: 'occurredAt',
          header: t(($) => $.settings.auditLog.time),
          cell: ({ row: { original: entry } }) => formatDateTime(entry.occurredAt),
        },
        {
          accessorKey: 'actor',
          header: t(($) => $.settings.auditLog.actor),
          cell: ({ row: { original: entry } }) => (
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
          accessorKey: 'action',
          header: t(($) => $.settings.auditLog.action),
          cell: ({ row: { original: entry } }) => <AuditActionName action={entry.action} />,
        },
        ...columns,
      ]}
    />
  )
}

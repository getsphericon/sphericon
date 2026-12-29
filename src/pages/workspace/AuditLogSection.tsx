import { Button, Group, Stack, Text, useModalCloseGuard } from '@mantine/core'
import { IconHistory } from '@tabler/icons-react'
import { useQuery, useQueryClient, useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import {
  AuditExportAction,
  AuditFilterBar,
  AuditLogTable,
  FilterValue,
} from '../../components/AuditLogTable.tsx'
import { SelectChip } from '../../components/FilterInputs.tsx'
import { Icon } from '../../components/Icon.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { MenuItemLink } from '../../components/RouterLink.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  AuditAction as zAuditAction,
  RetentionDays as zRetentionDays,
  SiteAuditRetentionInput as zSiteAuditRetentionInput,
} from '../../generated/site-orval/forms.ts'
import type { AuditEntryResource, SiteAuditRetention } from '../../generated/site-orval/models.ts'
import {
  getSiteAuditFacetsSuspenseQueryOptions,
  getSiteAuditExportSuspenseQueryOptions,
  getSiteAuditGetRetentionSuspenseQueryOptions,
  getSiteAuditListQueryOptions,
  useSiteAuditSetRetention,
} from '../../generated/site-orval/site-audit/site-audit.ts'
import { useActionModal } from '../../hooks/useActionModal.tsx'
import { useAuditLogOffered } from '../../hooks/useAuditLogOffered.ts'
import { useTimeZone } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as auditLogRoute } from '../../routes/workspaces/$workspaceId/settings/audit-log.tsx'
import { hasErrorStatus } from '../../utils/apiErrors.ts'
import { auditQuery, withAction, withCurrent, withValue } from '../../utils/auditFilter.ts'
import type { AuditFilter } from '../../utils/auditFilter.ts'
import { boundsOf } from '../../utils/bounds.ts'
import { auditListParams } from '../../utils/listParams.ts'

const RETENTION_DAYS = boundsOf(zRetentionDays)
// The API answers 402 without an Enterprise license and 403 to a plain member; in both
// cases the section is simply not offered.
const HIDDEN_STATUSES = [402, 403]

function isHidden(error: unknown) {
  return hasErrorStatus(error, HIDDEN_STATUSES)
}

interface FilterProps {
  filter: AuditFilter
  onFilterChange: (filter: AuditFilter) => void
}

// The page of the log the route's search holds, and the move to another: a filter change is a
// navigation that leaves the page out, which starts again from the first.
interface PageProps extends FilterProps {
  page: number
  onPageChange: (page: number) => void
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

// The filter that narrows the log to an entry's target: its type, and its id when it has one.
function targetFilter(filter: AuditFilter, { type, id }: AuditEntryResource['target']) {
  return withValue(withValue(filter, 'targetType', type), 'targetId', id)
}

// What an entry of the Workspace's log shows under its changed fields: the request and client
// address it came from, each a value that narrows the log to its entries.
function EntryOrigin({
  entry,
  filter,
  onFilterChange,
}: FilterProps & { entry: AuditEntryResource }) {
  const { t } = useTranslation()
  return (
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
  )
}

// AuditEntries is the Workspace's log, under a boundary that holds the facets' first load. A refusal
// of the log (no license, no permission) shows nothing.
function AuditEntries(props: PageProps & { workspaceId: string }) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<TableSkeleton />}
      errorTitle={t(($) => $.settings.auditLog.loadError)}
      renderError={(error) => (isHidden(error) ? null : undefined)}
    >
      <AuditTable {...props} />
    </QueryBoundary>
  )
}

function AuditTable({
  workspaceId,
  filter,
  page,
  onFilterChange,
  onPageChange,
}: PageProps & { workspaceId: string }) {
  const { t } = useTranslation()
  const timeZone = useTimeZone()
  const facets = useSuspenseQuery(getSiteAuditFacetsSuspenseQueryOptions(workspaceId))
  const offered = useAuditLogOffered(workspaceId)
  const queryClient = useQueryClient()

  return (
    <AuditLogTable
      options={getSiteAuditListQueryOptions(workspaceId, auditListParams(filter, page, timeZone))}
      filter={filter}
      onFilterChange={onFilterChange}
      onPageChange={onPageChange}
      filterBar={
        <AuditFilterBar
          facets={facets.data}
          filter={filter}
          onFilterChange={onFilterChange}
          withAction={(value) => withAction(filter, value, zAuditAction)}
        >
          <SelectChip
            label={t(($) => $.settings.auditLog.targetType)}
            shown={filter.targetType ?? null}
            placeholder={t(($) => $.settings.auditLog.anyTarget)}
            data={withCurrent(facets.data.targetTypes, filter.targetType)}
            value={filter.targetType ?? null}
            onChange={(value) => onFilterChange(withValue(filter, 'targetType', value))}
          />
        </AuditFilterBar>
      }
      tableActions={
        offered ? (
          <AuditExportAction
            // Export the same filtered entries shown in the grid.
            load={async () =>
              queryClient.query({
                ...getSiteAuditExportSuspenseQueryOptions(
                  workspaceId,
                  auditQuery(filter, timeZone),
                ),
                staleTime: 0,
                gcTime: 0,
              })
            }
            fileName={`audit-log-${workspaceId}.csv`}
          />
        ) : null
      }
      columns={[
        {
          accessorKey: 'target',
          header: t(($) => $.settings.auditLog.target),
          cell: ({ row: { original: entry } }) => (
            <FilterValue next={targetFilter(filter, entry.target)} onFilterChange={onFilterChange}>
              <TargetLabel entry={entry} />
            </FilterValue>
          ),
        },
      ]}
      details={{
        has: (entry) => Boolean(entry.requestId ?? entry.ip),
        content: (entry) => (
          <EntryOrigin entry={entry} filter={filter} onFilterChange={onFilterChange} />
        ),
      }}
    />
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
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const cancel = useModalCloseGuard()
  const values: RetentionValues = retention
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: zSiteAuditRetentionInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteAuditSetRetention({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.settings.auditLog.retentionSaved))
        return onClose()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.auditLog.retentionError),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(value: RetentionValues) {
    await mutation.mutateAsync({ workspaceId, data: value })
  }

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
            <Button variant="default" onClick={cancel}>
              {t(($) => $.actions.cancel)}
            </Button>
            <Button type="submit" loading={mutation.isPending}>
              {t(($) => $.actions.save)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={mutation.isPending} />
      </form.AppForm>
    </>
  )
}

// RetentionControl is the Enterprise advanced-retention window for the log: the window as it
// stands, and its form in a modal to change it. It is mounted only with audit:configure and renders
// nothing without the license.
function RetentionControl({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const query = useQuery(getSiteAuditGetRetentionSuspenseQueryOptions(workspaceId))
  const { open, modal } = useActionModal(
    t(($) => $.settings.auditLog.retentionTitle),
    (close) =>
      query.data ? (
        <RetentionForm workspaceId={workspaceId} retention={query.data} onClose={close} />
      ) : null,
  )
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
      {modal}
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
      leftSection={<Icon icon={IconHistory} />}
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
  page = 1,
  onFilterChange,
  onPageChange,
  canConfigureRetention,
}: {
  workspaceId: string
  filter?: AuditFilter
  page?: number
  onFilterChange: (filter: AuditFilter) => void
  onPageChange: (page: number) => void
  canConfigureRetention: boolean
}) {
  const probe = useQuery(getSiteAuditListQueryOptions(workspaceId, { pageSize: 1 }))
  if (isHidden(probe.error)) {
    return null
  }

  return (
    <Stack>
      {canConfigureRetention ? <RetentionControl workspaceId={workspaceId} /> : null}
      <AuditEntries
        workspaceId={workspaceId}
        filter={filter}
        page={page}
        onFilterChange={onFilterChange}
        onPageChange={onPageChange}
      />
    </Stack>
  )
}

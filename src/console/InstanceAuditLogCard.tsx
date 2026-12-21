import { Card, EmptyState, Stack, Text, Title } from '@mantine/core'
import { startTransition, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { AuditActionName } from '../components/AuditActionName.tsx'
import { CursorTable } from '../components/CursorTable.tsx'
import { QueryBoundary } from '../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../components/Skeletons.tsx'
import { InstanceAuditAction } from '../generated/staff-orval/models.ts'
import type { StaffInstanceAuditEntryResource } from '../generated/staff-orval/models.ts'
import { getStaffInstanceListAuditEntriesSuspenseInfiniteQueryOptions } from '../generated/staff-orval/staffmember-instance/staffmember-instance.ts'
import { AuditActionFilter } from './AuditActionFilter.tsx'
import { formatDateTime } from './format.ts'

const PAGE_SIZE = 25

// One side of a changed field, absent where there was no value (no "from") or it was cleared (no
// "to").
function side(change: unknown, key: 'from' | 'to'): string | undefined {
  if (typeof change !== 'object' || change === null || !(key in change)) {
    return undefined
  }
  return String(Reflect.get(change, key))
}

// One changed field of an entry: its old and its new value.
function FieldChange({ field, change }: { field: string; change: unknown }) {
  const { t } = useTranslation()
  const none = t(($) => $.console.instance.auditLog.noValue)
  return (
    <Text size="sm">
      {t(($) => $.console.instance.auditLog.change, {
        field,
        from: side(change, 'from') ?? none,
        to: side(change, 'to') ?? none,
      })}
    </Text>
  )
}

function Changes({ entry }: { entry: StaffInstanceAuditEntryResource }) {
  return Object.entries(entry.diff).map(([field, change]) => (
    <FieldChange key={field} field={field} change={change} />
  ))
}

// The log's entries: the picked action filters the list's own query. The card changes it in a
// transition, so the rows shown stay until the filtered ones are in.
function AuditRows({
  action,
  onActionChange,
}: {
  action: string | null
  onActionChange: (action: string | null) => void
}) {
  const { t } = useTranslation()
  const params = { limit: PAGE_SIZE, ...(action && { action }) }

  return (
    <CursorTable
      options={getStaffInstanceListAuditEntriesSuspenseInfiniteQueryOptions(params)}
      loadMoreLabel={t(($) => $.console.instance.auditLog.loadMore)}
      loadErrorTitle={t(($) => $.console.instance.auditLog.loadError)}
      rowClick="none"
      getRowId={(entry) => entry.id}
      emptyState={
        <EmptyState
          title={
            action ? t(($) => $.table.noSearchResults) : t(($) => $.console.instance.auditLog.empty)
          }
        />
      }
      toolbarFilter={
        <AuditActionFilter
          actions={Object.values(InstanceAuditAction)}
          value={action}
          onChange={onActionChange}
        />
      }
      columns={[
        {
          id: 'occurredAt',
          header: t(($) => $.console.instance.auditLog.time),
          cell: ({ row: { original: entry } }) => formatDateTime(entry.occurredAt),
        },
        {
          id: 'actor',
          header: t(($) => $.console.instance.auditLog.actor),
          cell: ({ row: { original: entry } }) =>
            entry.actor?.email ?? t(($) => $.console.instance.auditLog.actorSystem),
        },
        {
          id: 'action',
          header: t(($) => $.console.instance.auditLog.action),
          cell: ({ row: { original: entry } }) => <AuditActionName action={entry.action} />,
        },
        {
          id: 'changes',
          header: t(($) => $.console.instance.auditLog.changes),
          cell: ({ row: { original: entry } }) => <Changes entry={entry} />,
        },
      ]}
    />
  )
}

// The Instance audit log (ADR 0070), newest first: which Staff member changed which setting of the
// Instance itself, from what to what.
export function InstanceAuditLogCard() {
  const { t } = useTranslation()
  const [action, setAction] = useState<string | null>(null)

  return (
    <Card withBorder>
      <Stack>
        <Title order={4}>{t(($) => $.console.instance.auditLog.title)}</Title>
        <Text size="sm" c="dimmed">
          {t(($) => $.console.instance.auditLog.description)}
        </Text>
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.console.instance.auditLog.loadError)}
        >
          <AuditRows
            action={action}
            onActionChange={(next) => {
              startTransition(() => {
                setAction(next)
              })
            }}
          />
        </QueryBoundary>
      </Stack>
    </Card>
  )
}

import { Card, EmptyState, Stack, Text, Title } from '@mantine/core'
import { useSuspenseInfiniteQuery } from '@tanstack/react-query'
import { useDeferredValue, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { AuditActionName } from '../components/AuditActionName.tsx'
import { DataTable } from '../components/DataTable.tsx'
import { LoadMore } from '../components/LoadMore.tsx'
import { QueryBoundary } from '../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../components/Skeletons.tsx'
import { staffInstanceListAuditEntriesInfiniteOptions } from '../generated/staff/@tanstack/react-query.gen.ts'
import { InstanceAuditAction } from '../generated/staff/types.gen.ts'
import type { StaffInstanceAuditEntryResource } from '../generated/staff/types.gen.ts'
import { suspenseInfinite } from '../utils/suspenseInfinite.ts'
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

// The log's entries, read a page at a time: the first under the card's boundary, each next one
// beneath the rows already shown.
function AuditRows() {
  const { t } = useTranslation()
  const [picked, setPicked] = useState<string | null>(null)
  const action = useDeferredValue(picked)
  const options = { query: { limit: PAGE_SIZE, ...(action && { action }) } }
  const listOptions = suspenseInfinite(staffInstanceListAuditEntriesInfiniteOptions(options))
  const query = useSuspenseInfiniteQuery({
    ...listOptions,
    // The empty cursor is the log's start.
    initialPageParam: '',
    getNextPageParam: (page) => page.nextCursor ?? undefined,
  })
  const items = query.data.pages.flatMap((page) => page.items)

  return (
    <>
      <DataTable
        toolbarFilter={
          <AuditActionFilter
            actions={Object.values(InstanceAuditAction)}
            value={picked}
            onChange={setPicked}
          />
        }
        refreshQueryKey={listOptions.queryKey}
        rowClick="none"
        data={items}
        getRowId={(entry) => entry.id}
        emptyState={
          <EmptyState
            title={
              action
                ? t(($) => $.table.noSearchResults)
                : t(($) => $.console.instance.auditLog.empty)
            }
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
      <LoadMore
        query={query}
        label={t(($) => $.console.instance.auditLog.loadMore)}
        errorTitle={t(($) => $.console.instance.auditLog.loadError)}
      />
    </>
  )
}

// The Instance audit log (ADR 0070), newest first: which Staff member changed which setting of the
// Instance itself, from what to what.
export function InstanceAuditLogCard() {
  const { t } = useTranslation()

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
          <AuditRows />
        </QueryBoundary>
      </Stack>
    </Card>
  )
}

import { Card, Stack, Text, Title } from '@mantine/core'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { AuditActionName } from '../components/AuditActionName.tsx'
import { PagedTable } from '../components/PagedTable.tsx'
import { InstanceAuditAction } from '../generated/staff-orval/models.ts'
import type { StaffInstanceAuditEntryResource } from '../generated/staff-orval/models.ts'
import { getStaffInstanceListAuditEntriesQueryOptions } from '../generated/staff-orval/staffmember-instance/staffmember-instance.ts'
import { Route as consoleInstanceRoute } from '../routes/console/_authed/instance.tsx'
import { withPage } from '../searchSchemas.ts'
import { staffAuditParams } from '../utils/staffAuditParams.ts'
import { AuditActionFilter } from './AuditActionFilter.tsx'
import { formatDateTime } from './format.ts'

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

// The log's entries, a numbered page at a time: the page and the picked action are the route's
// search, which preloads the page; a change of the action starts again from the first page.
function AuditRows() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const search = consoleInstanceRoute.useSearch()
  const action = search.action ?? null

  return (
    <PagedTable
      options={getStaffInstanceListAuditEntriesQueryOptions(staffAuditParams(search))}
      onPageChange={(next) => void navigate({ to: '.', search: withPage(next) })}
      collection={t(($) => $.console.instance.auditLog.title)}
      showToolbarTitle={false}
      loadErrorTitle={t(($) => $.console.instance.auditLog.loadError)}
      rowClick="none"
      empty={{
        title: action
          ? t(($) => $.table.noSearchResults)
          : t(($) => $.console.instance.auditLog.empty),
      }}
      searchField={
        <AuditActionFilter
          actions={Object.values(InstanceAuditAction)}
          value={action}
          onChange={(next) =>
            void navigate({
              to: '.',
              search: (prev) => ({ ...prev, action: next ?? undefined, page: 1 }),
            })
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
        <AuditRows />
      </Stack>
    </Card>
  )
}

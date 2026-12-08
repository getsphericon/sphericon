import { Card, EmptyState, Stack, Title } from '@mantine/core'
import { useSuspenseInfiniteQuery } from '@tanstack/react-query'
import { useDeferredValue, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { AuditActionName } from '../components/AuditActionName.tsx'
import { CredentialNote } from '../components/CredentialNote.tsx'
import { DataTable } from '../components/DataTable.tsx'
import { LoadMore } from '../components/LoadMore.tsx'
import { QueryBoundary } from '../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../components/Skeletons.tsx'
import { AuditAction } from '../generated/site/types.gen.ts'
import { staffWorkspaceAuditListInfiniteOptions } from '../generated/staffee/@tanstack/react-query.gen.ts'
import type { StaffAuditEntryResource } from '../generated/staffee/types.gen.ts'
import { suspenseInfinite } from '../utils/suspenseInfinite.ts'
import { AuditActionFilter } from './AuditActionFilter.tsx'
import { formatDateTime } from './format.ts'

const PAGE_SIZE = 25

function ActorLabel({ entry }: { entry: StaffAuditEntryResource }) {
  const { t } = useTranslation()
  const { kind, name, id } = entry.actor
  if (kind === 'system') {
    return t(($) => $.console.workspace.auditLog.actorSystem)
  }
  if (kind === 'api_token') {
    return name ?? t(($) => $.console.workspace.auditLog.actorToken, { id: id ?? '' })
  }
  // A Staff member arrives already as "Sphericon staff", with no id.
  return name ?? id ?? ''
}

function targetLabel({ target }: StaffAuditEntryResource) {
  const detail = target.name ?? (target.id ? `#${target.id}` : '')
  return detail ? `${target.type} ${detail}` : target.type
}

// The log's entries, read a page at a time: the first under the card's boundary, each next one
// beneath the rows already shown.
function AuditRows({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const [picked, setPicked] = useState<string | null>(null)
  const action = useDeferredValue(picked)
  const options = { path: { workspaceId }, query: { limit: PAGE_SIZE, ...(action && { action }) } }
  const listOptions = suspenseInfinite(staffWorkspaceAuditListInfiniteOptions(options))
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
            actions={Object.values(AuditAction)}
            value={picked}
            onChange={setPicked}
          />
        }
        refreshQueryKey={listOptions.queryKey}
        rowClick="none"
        tableLayout="auto"
        textOverflow="wrap"
        data={items}
        getRowId={(entry) => entry.id}
        emptyState={
          <EmptyState
            title={
              action
                ? t(($) => $.table.noSearchResults)
                : t(($) => $.console.workspace.auditLog.empty)
            }
          />
        }
        columns={[
          {
            id: 'occurredAt',
            header: t(($) => $.console.workspace.auditLog.time),
            cell: ({ row: { original: entry } }) => formatDateTime(entry.occurredAt),
          },
          {
            id: 'actor',
            header: t(($) => $.console.workspace.auditLog.actor),
            cell: ({ row: { original: entry } }) => (
              <>
                <ActorLabel entry={entry} />
                {entry.credential ? <CredentialNote credential={entry.credential} /> : null}
              </>
            ),
          },
          {
            id: 'action',
            header: t(($) => $.console.workspace.auditLog.action),
            cell: ({ row: { original: entry } }) => <AuditActionName action={entry.action} />,
          },
          {
            id: 'target',
            header: t(($) => $.console.workspace.auditLog.target),
            cell: ({ row: { original: entry } }) => targetLabel(entry),
          },
        ]}
      />
      <LoadMore
        query={query}
        label={t(($) => $.console.workspace.auditLog.loadMore)}
        errorTitle={t(($) => $.console.workspace.auditLog.loadError)}
      />
    </>
  )
}

// A Workspace's Audit log, newest first: who changed what, so a Staff member can see recent
// changes made by its team.
export function AuditLogCard({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()

  return (
    <Card withBorder>
      <Stack>
        <Title order={4}>{t(($) => $.console.workspace.auditLog.title)}</Title>
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.console.workspace.auditLog.loadError)}
        >
          <AuditRows workspaceId={workspaceId} />
        </QueryBoundary>
      </Stack>
    </Card>
  )
}

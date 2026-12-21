import { Card, EmptyState, Stack } from '@mantine/core'
import { startTransition, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { AuditActionName } from '../components/AuditActionName.tsx'
import { CredentialNote } from '../components/CredentialNote.tsx'
import { CursorTable } from '../components/CursorTable.tsx'
import { QueryBoundary } from '../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../components/Skeletons.tsx'
import type { StaffAuditEntryResource } from '../generated/staffee-orval/models.ts'
import { AuditAction } from '../generated/staffee-orval/models.ts'
import { getStaffWorkspaceAuditListSuspenseInfiniteQueryOptions } from '../generated/staffee-orval/staffmember-workspaces/staffmember-workspaces.ts'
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

// The log's entries: the picked action filters the list's own query. The card changes it in a
// transition, so the rows shown stay until the filtered ones are in.
function AuditRows({
  workspaceId,
  action,
  onActionChange,
}: {
  workspaceId: string
  action: string | null
  onActionChange: (action: string | null) => void
}) {
  const { t } = useTranslation()
  const params = { limit: PAGE_SIZE, ...(action && { action }) }

  return (
    <CursorTable
      options={getStaffWorkspaceAuditListSuspenseInfiniteQueryOptions(workspaceId, params)}
      loadMoreLabel={t(($) => $.console.workspace.auditLog.loadMore)}
      loadErrorTitle={t(($) => $.console.workspace.auditLog.loadError)}
      rowClick="none"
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
      toolbarFilter={
        <AuditActionFilter
          actions={Object.values(AuditAction)}
          value={action}
          onChange={onActionChange}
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
  )
}

// A Workspace's Audit log, newest first: who changed what, so a Staff member can see recent
// changes made by its team.
export function AuditLogCard({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const [action, setAction] = useState<string | null>(null)

  return (
    <Card withBorder>
      <Stack>
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.console.workspace.auditLog.loadError)}
        >
          <AuditRows
            workspaceId={workspaceId}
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

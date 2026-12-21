import { Card, Stack } from '@mantine/core'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { AuditActionName } from '../components/AuditActionName.tsx'
import { CredentialNote } from '../components/CredentialNote.tsx'
import { PagedTable } from '../components/PagedTable.tsx'
import type { StaffAuditEntryResource } from '../generated/staffee-orval/models.ts'
import { AuditAction } from '../generated/staffee-orval/models.ts'
import { getStaffWorkspaceAuditListQueryOptions } from '../generated/staffee-orval/staffmember-workspaces/staffmember-workspaces.ts'
import { Route as consoleWorkspaceRoute } from '../routes/console/_authed/_enterprise/workspaces.$workspaceId.tsx'
import { withPage } from '../searchSchemas.ts'
import { staffAuditParams } from '../utils/staffAuditParams.ts'
import { AuditActionFilter } from './AuditActionFilter.tsx'
import { formatDateTime } from './format.ts'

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

// The log's entries, a numbered page at a time: the page and the picked action are the route's
// search, which preloads the page; a change of the action starts again from the first page.
function AuditRows({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const search = consoleWorkspaceRoute.useSearch()
  const action = search.action ?? null

  return (
    <PagedTable
      options={getStaffWorkspaceAuditListQueryOptions(workspaceId, staffAuditParams(search))}
      onPageChange={(next) => void navigate({ to: '.', search: withPage(next) })}
      collection={t(($) => $.console.workspace.auditLog.title)}
      showToolbarTitle={false}
      loadErrorTitle={t(($) => $.console.workspace.auditLog.loadError)}
      rowClick="none"
      empty={{
        title: action
          ? t(($) => $.table.noSearchResults)
          : t(($) => $.console.workspace.auditLog.empty),
      }}
      searchField={
        <AuditActionFilter
          actions={Object.values(AuditAction)}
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
  return (
    <Card withBorder>
      <Stack>
        <AuditRows workspaceId={workspaceId} />
      </Stack>
    </Card>
  )
}

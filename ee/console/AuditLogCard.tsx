import { Card } from '@mantine/core'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { AuditActionName } from '#core/components/AuditActionName.tsx'
import { CredentialNote } from '#core/components/CredentialNote.tsx'
import { PagedTable } from '#core/components/PagedTable.tsx'
import { AuditActionFilter } from '#core/console/AuditActionFilter.tsx'
import { formatDateTime } from '#core/console/format.ts'
import { withPage } from '#core/searchSchemas.ts'
import { staffAuditParams } from '#core/utils/listParams.ts'

import type { StaffAuditEntryResource } from './generated/staffee-orval/models.ts'
import { AuditAction } from './generated/staffee-orval/models.ts'
import { getStaffWorkspaceAuditListQueryOptions } from './generated/staffee-orval/staffmember-workspaces/staffmember-workspaces.ts'
import { Route as consoleWorkspaceRoute } from './routes/console/_authed/_enterprise/workspaces.$workspaceId.tsx'

function ActorLabel({ entry }: { entry: StaffAuditEntryResource }) {
  const { t } = useTranslation('edition')
  const { kind, name, id } = entry.actor
  if (kind === 'system') {
    return t(($) => $.workspace.auditLog.actorSystem)
  }
  if (kind === 'api_token') {
    return name ?? t(($) => $.workspace.auditLog.actorToken, { id: id ?? '' })
  }
  // A Staff member arrives already as "Sphericon staff", with no id.
  return name ?? id ?? ''
}

function targetLabel({ target }: StaffAuditEntryResource) {
  const detail = target.name ?? (target.id ? `#${target.id}` : '')
  return detail ? `${target.type} ${detail}` : target.type
}

// A Workspace's Audit log, newest first: who changed what, so a Staff member can see recent
// changes made by its team. A numbered page at a time: the page and the picked action are the
// route's search, which preloads the page.
export function AuditLogCard({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation('edition')
  const navigate = useNavigate()
  const search = consoleWorkspaceRoute.useSearch()
  const action = search.action ?? null

  return (
    <Card withBorder>
      <PagedTable
        options={getStaffWorkspaceAuditListQueryOptions(workspaceId, staffAuditParams(search))}
        onPageChange={(next) => void navigate({ to: '.', search: withPage(next) })}
        collection={t(($) => $.workspace.auditLog.title)}
        showToolbarTitle={false}
        loadErrorTitle={t(($) => $.workspace.auditLog.loadError)}
        rowClick="none"
        empty={{
          title: action
            ? t(($) => $.table.noSearchResults, { ns: 'translation' })
            : t(($) => $.workspace.auditLog.empty),
        }}
        searchField={<AuditActionFilter actions={Object.values(AuditAction)} value={action} />}
        columns={[
          {
            id: 'occurredAt',
            header: t(($) => $.workspace.auditLog.time),
            cell: ({ row: { original: entry } }) => formatDateTime(entry.occurredAt),
          },
          {
            id: 'actor',
            header: t(($) => $.workspace.auditLog.actor),
            cell: ({ row: { original: entry } }) => (
              <>
                <ActorLabel entry={entry} />
                {entry.credential ? <CredentialNote credential={entry.credential} /> : null}
              </>
            ),
          },
          {
            id: 'action',
            header: t(($) => $.workspace.auditLog.action),
            cell: ({ row: { original: entry } }) => <AuditActionName action={entry.action} />,
          },
          {
            id: 'target',
            header: t(($) => $.workspace.auditLog.target),
            cell: ({ row: { original: entry } }) => targetLabel(entry),
          },
        ]}
      />
    </Card>
  )
}

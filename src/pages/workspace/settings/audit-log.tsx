import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { Route as auditLogRoute } from '../../../routes/workspaces/$workspaceId/settings/audit-log.tsx'
import { withPage } from '../../../searchSchemas.ts'
import type { AuditFilter } from '../../../utils/auditFilter.ts'
import { can } from '../../../utils/permissions.ts'
import { AuditLogSection } from '../AuditLogSection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

// The log is read with audit:read, so anyone without it sees the title and no section; its
// retention is set with audit:configure.
export function AuditLogPage() {
  const { t } = useTranslation()
  const { workspaceId } = auditLogRoute.useParams()
  const navigate = useNavigate()
  const routeNavigate = auditLogRoute.useNavigate()
  // The Audit log filter rides in the route's search, validated by the route.
  const { page, ...auditFilter } = auditLogRoute.useSearch()
  // A new filter leaves the page out of the search, which starts again from the first.
  const setAuditFilter = (filter: AuditFilter) =>
    void navigate({ to: auditLogRoute.to, params: { workspaceId }, search: filter })

  return (
    <SettingsFrame workspaceId={workspaceId} title={t(($) => $.settings.nav.auditLog)}>
      {(workspace) =>
        can(workspace, 'audit:read') ? (
          <AuditLogSection
            workspaceId={workspace.id}
            filter={auditFilter}
            page={page}
            onFilterChange={setAuditFilter}
            onPageChange={(next) => void routeNavigate({ search: withPage(next) })}
            canConfigureRetention={can(workspace, 'audit:configure')}
          />
        ) : null
      }
    </SettingsFrame>
  )
}

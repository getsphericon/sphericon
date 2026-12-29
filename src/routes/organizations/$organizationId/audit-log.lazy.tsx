import { createLazyFileRoute } from '@tanstack/react-router'

import { OrganizationAuditLogPage } from '../../../pages/organization/audit-log.tsx'

export const Route = createLazyFileRoute('/organizations/$organizationId/audit-log')({
  component: OrganizationAuditLogPage,
})

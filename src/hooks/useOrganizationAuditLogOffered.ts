import { useQuery } from '@tanstack/react-query'

import { getSiteOrganizationAuditListQueryOptions } from '../generated/site-orval/site-organization-audit/site-organization-audit.ts'

// useOrganizationAuditLogOffered tells whether the Organization audit log is offered, as
// useAuditLogOffered tells it of a Workspace's: a probe of one entry, which an Instance without an
// Enterprise license refuses (402). With `enabled` false (no Organization Owner) nothing is asked.
export function useOrganizationAuditLogOffered(organizationId: string, enabled: boolean): boolean {
  return useQuery({
    ...getSiteOrganizationAuditListQueryOptions(organizationId, { pageSize: 1 }),
    enabled,
    retry: false,
    staleTime: 5 * 60_000,
  }).isSuccess
}

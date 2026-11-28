import { useQuery } from '@tanstack/react-query'

import { siteAuditListOptions } from '../generated/site/@tanstack/react-query.gen.ts'

// useAuditLogOffered tells whether the Audit log is offered to the User in the Workspace: a probe
// of one entry, which a plain member (403) and an Instance without an Enterprise license (402) are
// refused. What leads into the log (a row's history, the export) shows only where it holds; with
// `enabled` false (no row to offer it on) nothing is asked. A refusal is an answer, not a failure to
// retry; an offered log stays offered for a while, with no probe on every mount and window focus.
export function useAuditLogOffered(workspaceId: string, enabled = true): boolean {
  return useQuery({
    ...siteAuditListOptions({ path: { workspaceId }, query: { limit: 1 } }),
    enabled,
    retry: false,
    staleTime: 5 * 60_000,
  }).isSuccess
}

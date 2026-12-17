import { queryOptions, useQuery } from '@tanstack/react-query'

import { siteConnectionsCheck } from '../../../generated/site/sdk.gen.ts'
import type { ConnectionCheck } from '../../../generated/site/types.gen.ts'

// What the connection check says of an account: `confirmed` when the Provider answered, `refused`
// when it answered that access is not there, `unconfirmed` when the check failed or the Provider
// could not say. The check is a manager of integrations' (its permission): the page runs it when it
// opens and again on request, and another reader has no check, so `report` stays empty.
export function useAccountAccess(workspaceId: string, connectionId: string, canCheck: boolean) {
  const check = useQuery(
    queryOptions({
      queryKey: ['sending-account-check', workspaceId, connectionId],
      queryFn: async ({ signal }) => {
        const response = await siteConnectionsCheck({
          path: { workspaceId, id: connectionId },
          signal,
          throwOnError: true,
        })
        return response.data
      },
      enabled: canCheck,
      retry: false,
      refetchOnWindowFocus: false,
    }),
  )
  const report: ConnectionCheck | undefined = check.data
  const answered =
    report !== undefined && report.access !== 'unknown' && report.issue !== 'temporarilyUnavailable'
  let state: 'working' | 'refused' | 'unconfirmed' | 'unchecked' = 'unchecked'
  if (canCheck) {
    state = 'unconfirmed'
    if (answered) {
      state = report.access === 'available' ? 'working' : 'refused'
    }
  }
  return { state, report, checking: check.isFetching, recheck: () => void check.refetch() }
}

export type AccountAccess = ReturnType<typeof useAccountAccess>

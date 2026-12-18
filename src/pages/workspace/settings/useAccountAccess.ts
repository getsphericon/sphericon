import { queryOptions, useQuery } from '@tanstack/react-query'

import { siteConnectionsCheck } from '../../../generated/site/sdk.gen.ts'
import type { ConnectionCheck, ConnectionResource } from '../../../generated/site/types.gen.ts'

// What the connection check says of an account: `confirmed` when the Provider answered, `refused`
// when it answered that access is not there, `unconfirmed` when the check failed or the Provider
// could not say. The check is a manager of integrations' (its permission): the page runs it when it
// opens and again on request, and another reader has no check, so `report` stays empty.
export function useAccountAccess(
  { id: connectionId, settingsVersion }: Pick<ConnectionResource, 'id' | 'settingsVersion'>,
  workspaceId: string,
  canCheck: boolean,
) {
  const check = useQuery(
    queryOptions({
      // Hand-written because the contract has the check as a POST, so the generated client offers
      // it as a mutation, which is not read when a page opens. It is keyed by the version of the
      // account's settings, so replacing the credentials checks again, and it is `static`, so the
      // QueryClient's invalidation after every other write on the page does not run it again: the
      // button and the version are what run it.
      queryKey: ['sending-account-check', workspaceId, connectionId, settingsVersion],
      queryFn: async ({ signal }) => {
        const response = await siteConnectionsCheck({
          path: { workspaceId, id: connectionId },
          signal,
          throwOnError: true,
        })
        return response.data
      },
      enabled: canCheck,
      staleTime: 'static',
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

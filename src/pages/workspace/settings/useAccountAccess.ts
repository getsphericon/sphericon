import { queryOptions, useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { siteConnectionsCheck } from '../../../generated/site/sdk.gen.ts'
import type {
  ConnectionCheck,
  ConnectionResource,
  SiteIntegrationResource,
} from '../../../generated/site/types.gen.ts'
import { useNotify } from '../../../hooks/useNotify.ts'

function stateOf(value: ConnectionCheck | undefined) {
  const answered =
    value !== undefined && value.access !== 'unknown' && value.issue !== 'temporarilyUnavailable'
  if (!answered) {
    return 'unconfirmed'
  }
  return value.access === 'available' ? 'working' : 'refused'
}

// What the connection check says of an account: `confirmed` when the Provider answered, `refused`
// when it answered that access is not there, `unconfirmed` when the check failed or the Provider
// could not say. The check is a manager of integrations' (its permission): the page runs it when it
// opens and again on request, and another reader has no check, so `report` stays empty.
export function useAccountAccess({
  connection: { id: connectionId, settingsVersion },
  workspaceId,
  canCheck,
  bot,
}: {
  connection: Pick<ConnectionResource, 'id' | 'settingsVersion'>
  workspaceId: string
  canCheck: boolean
  bot: SiteIntegrationResource | undefined
}) {
  const { t } = useTranslation()
  const notify = useNotify()
  const check = useQuery(
    queryOptions({
      // Hand-written because the contract has the check as a POST, so the generated client offers
      // it as a mutation, which is not read when a page opens. The settings version describes the schema and
      // can stay the same across a credential change. The access form rechecks after a save.
      // A bot can acquire a new webhook on an edit. Key the check by its revision without
      // storing the webhook URL in the cache key.
      queryKey: [
        'sending-account-check',
        workspaceId,
        connectionId,
        settingsVersion,
        bot?.id,
        bot?.revision,
      ],
      gcTime: 0,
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
  const report: ConnectionCheck | undefined = canCheck && !check.isError ? check.data : undefined
  const state: 'working' | 'refused' | 'unconfirmed' | 'unchecked' = canCheck
    ? stateOf(report)
    : 'unchecked'
  // A check on request keeps the last report on screen while it runs and says its outcome in a toast
  // (docs/standards/ui.md, "Loading"); the check a page makes when it opens is silent.
  async function recheck() {
    const result = await check.refetch()
    const outcome = result.isError ? 'unconfirmed' : stateOf(result.data)
    const words = {
      working: {
        outcome: 'success',
        title: t(($) => $.settings.sendingProviders.account.accessWorks),
      },
      refused: {
        outcome: 'error',
        title: t(($) => $.settings.sendingProviders.account.accessRefused),
      },
      unconfirmed: {
        outcome: 'warning',
        title: t(($) => $.settings.sendingProviders.account.accessUnconfirmed),
      },
    } as const
    notify({ ...words[outcome], message: t(($) => $.settings.sendingProviders.account.checkDone) })
  }
  return { state, report, checking: check.isFetching, recheck: () => void recheck() }
}

export type AccountAccess = ReturnType<typeof useAccountAccess>

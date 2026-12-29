import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import type {
  ConnectionCheck,
  ConnectionDetails,
  ConnectionResource,
  ProviderCapability,
  SiteIntegrationResource,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsCheckQueryKey,
  getSiteConnectionsCheckQueryOptions,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { useNotify } from '../../../hooks/useNotify.ts'

export function capabilityUnavailable(
  report: ConnectionCheck | undefined,
  capability: ProviderCapability,
) {
  return (
    report?.access === 'unavailable' ||
    report?.features.some(
      (feature) => feature.capability === capability && feature.availability === 'unavailable',
    ) === true
  )
}

export function importStreamUnavailable(report: ConnectionCheck | undefined, streamId: string) {
  return (
    report?.access === 'unavailable' ||
    report?.importStreams?.some(
      ({ id, availability }) => id === streamId && availability === 'unavailable',
    ) === true
  )
}

// Whether there is an account for a check or an authorization to speak of.
export function hasConnectionAccount(
  connection: Pick<ConnectionDetails, 'oauthMetadata' | 'canChangeAuthorization'>,
  oauth: boolean,
) {
  return oauth || Boolean(connection.oauthMetadata) || connection.canChangeAuthorization
}

function stateOf(value: ConnectionCheck | undefined) {
  const answered =
    value !== undefined && value.access !== 'unknown' && value.issue !== 'temporarilyUnavailable'
  if (!answered) {
    return 'unconfirmed'
  }
  return value.access === 'available' ? 'working' : 'refused'
}

interface CheckedAccount {
  workspaceId: string
  connection: Pick<ConnectionResource, 'id' | 'settingsVersion'>
  // The account's own senders.
  senders?: SiteIntegrationResource[] | undefined
}

// The one connection check of a Connection: a dialog, a page and a modal over the page read the same
// answer. `runs` says when showing a screen runs it: a page `once`, while nothing has the answer yet,
// and the dialog `always`, since opening it asks for a check. Without it the screen only reads the
// last answer and keeps it for the cache's usual time, so that a dialog opened again still knows it;
// an answer no such screen read goes with the screens that ran it, so a page opened later checks
// again.
export function useConnectionCheck({
  workspaceId,
  connection: { id: connectionId, settingsVersion },
  senders = [],
  runs,
}: CheckedAccount & { runs?: 'once' | 'always' | undefined }) {
  const bot = senders.find((sender) => sender.channel === 'telegram' && sender.enabled)
  const check = useQuery(
    getSiteConnectionsCheckQueryOptions(workspaceId, connectionId, {
      query: {
        // The generated key names the check, followed by what its answer depends on beyond the
        // request: the settings version describes the schema and can stay the same across a
        // credential change (the access form rechecks after a save), and a bot can acquire a new
        // webhook on an edit, so the check is keyed by its revision without storing the webhook URL in
        // the cache key.
        queryKey: [
          ...getSiteConnectionsCheckQueryKey(workspaceId, connectionId),
          settingsVersion,
          bot?.id,
          bot?.revision,
        ],
        ...(runs && { gcTime: 0 }),
        enabled: runs !== undefined,
        // A static answer is left alone by the refetch that follows every write.
        staleTime: runs === 'always' ? Number.POSITIVE_INFINITY : 'static',
        refetchOnMount: runs === 'always' ? 'always' : true,
        retry: false,
        refetchOnWindowFocus: false,
      },
    }),
  )
  return {
    report: check.data,
    failed: check.isError,
    checking: check.isFetching,
    recheck: check.refetch,
  }
}

// What the connection check says of an account: `confirmed` when the Provider answered, `refused`
// when it answered that access is not there, `unconfirmed` when the check failed or the Provider
// could not say. The check is a manager of integrations' (its permission): the page runs it when it
// opens and again on request, and another reader has no check, so `report` stays empty.
export function useAccountAccess({
  connection,
  workspaceId,
  canCheck,
  senders,
}: CheckedAccount & { canCheck: boolean }) {
  const { t } = useTranslation()
  const notify = useNotify()
  const check = useConnectionCheck({
    workspaceId,
    connection,
    senders,
    runs: canCheck ? 'once' : undefined,
  })
  const report: ConnectionCheck | undefined = canCheck && !check.failed ? check.report : undefined
  const state: 'working' | 'refused' | 'unconfirmed' | 'unchecked' = canCheck
    ? stateOf(report)
    : 'unchecked'
  // A check on request keeps the last report on screen while it runs and says its outcome in a toast
  // (docs/standards/ui.md, "Loading"); the check a page makes when it opens is silent.
  async function recheck() {
    const result = await check.recheck()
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
  return { state, report, checking: check.checking, recheck: () => void recheck() }
}

export type AccountAccess = ReturnType<typeof useAccountAccess>

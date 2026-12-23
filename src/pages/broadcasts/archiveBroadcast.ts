import { useTranslation } from 'react-i18next'

import type { BroadcastSendState } from '../../generated/site-orval/models.ts'
import {
  useSiteBroadcastsArchive,
  useSiteBroadcastsUnarchive,
} from '../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'

// A scheduled or sending Broadcast is not archived.
export function isArchivable(sendState: BroadcastSendState): boolean {
  return sendState !== 'scheduled' && sendState !== 'sending'
}

// Archive and Restore of a Broadcast, from its list row or its report.
export function useArchiveBroadcast() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const archive = useSiteBroadcastsArchive({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.broadcastArchived)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.broadcastArchiveErrorTitle),
        ),
    },
  })
  const restore = useSiteBroadcastsUnarchive({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.broadcastRestored)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.broadcastRestoreErrorTitle),
        ),
    },
  })
  return { archive, restore }
}

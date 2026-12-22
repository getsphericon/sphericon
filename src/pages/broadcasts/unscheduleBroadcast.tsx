import { useTranslation } from 'react-i18next'

import { useSiteBroadcastsUnschedule } from '../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { useNotify } from '../../hooks/useNotify.ts'
import { hasErrorStatus } from '../../utils/apiErrors.ts'

// Unschedule of a scheduled Broadcast, from its list row or its report. Schedule undoes it, so it
// acts on the click (docs/standards/ui.md, "Deleting").
export function useUnscheduleBroadcast(workspaceId: string) {
  const actionFeedback = useMutationFeedback()
  const notify = useNotify()

  const { t } = useTranslation()
  const unscheduleBroadcast = useSiteBroadcastsUnschedule({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.broadcastUnscheduled)),
      onError: (error) => {
        const title = t(($) => $.alerts.broadcastUnscheduleErrorTitle)
        // A 409 here means its sending started first, or another member unscheduled it. The server's
        // words name only the rule; the refused write has already read the Broadcast again.
        if (hasErrorStatus(error, [409])) {
          notify({
            outcome: 'error',
            title,
            message: t(($) => $.notifications.broadcastNoLongerScheduled),
          })
          return
        }
        actionFeedback.error(error, title)
      },
    },
  })

  return {
    unschedule: (broadcastId: string) => unscheduleBroadcast.mutate({ workspaceId, broadcastId }),
    isPending: unscheduleBroadcast.isPending,
  }
}

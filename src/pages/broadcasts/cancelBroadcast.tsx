import { useTranslation } from 'react-i18next'

import { useSiteBroadcastsCancel } from '../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'

// Cancel of a sending Broadcast (ADR 0150), from its list row or its report. It cannot be undone,
// so the confirmation names how many recipients have not been sent it yet and that what went out
// cannot be recalled; the toast after it says how many the cancel left unsent.
export function useCancelBroadcast(workspaceId: string) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const confirm = useConfirmation()
  const cancelBroadcast = useSiteBroadcastsCancel({
    mutation: {
      onSuccess: (cancelled) =>
        actionFeedback.success(
          t(($) => $.notifications.broadcastCancelled, { count: cancelled.unsent ?? 0 }),
        ),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.broadcastCancelErrorTitle),
        ),
    },
  })

  return (broadcast: { id: string; name: string; stats: { pendingCount: number } }) =>
    confirm({
      title: t(($) => $.broadcasts.cancel.title),
      name: broadcast.name,
      description: t(($) => $.broadcasts.cancel.description, {
        count: broadcast.stats.pendingCount,
      }),
      confirmLabel: t(($) => $.broadcasts.cancel.confirm),
      cancelLabel: t(($) => $.broadcasts.cancel.keep),
      onConfirm: () => cancelBroadcast.mutate({ workspaceId, broadcastId: broadcast.id }),
    })
}

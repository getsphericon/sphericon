import { useTranslation } from 'react-i18next'

import { useSiteBroadcastsContinue } from '../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'

// Continue confirms the outstanding recipient count and the decision to accept these refusals.
export function useContinueBroadcast(workspaceId: string) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const confirm = useConfirmation()
  const continueBroadcast = useSiteBroadcastsContinue({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.broadcastContinued)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.broadcastContinueErrorTitle),
        ),
    },
  })

  return (broadcast: {
    id: string
    name: string
    revision: number
    left: number
    contentRefused: boolean
  }) =>
    confirm({
      title: broadcast.contentRefused
        ? t(($) => $.broadcasts.continue.contentTitle, { name: broadcast.name })
        : t(($) => $.broadcasts.continue.title, { name: broadcast.name }),
      description: broadcast.contentRefused
        ? t(($) => $.broadcasts.continue.contentDescription, { count: broadcast.left })
        : t(($) => $.broadcasts.continue.description, { count: broadcast.left }),
      confirmLabel: t(($) => $.broadcasts.continue.confirm),
      cancelLabel: t(($) => $.broadcasts.continue.keep),
      onConfirm: () =>
        continueBroadcast.mutate({
          workspaceId,
          broadcastId: broadcast.id,
          data: { revision: broadcast.revision },
        }),
    })
}

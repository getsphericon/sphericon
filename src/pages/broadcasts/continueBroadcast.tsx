import { useTranslation } from 'react-i18next'

import { siteBroadcastsContinueMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'

// Continue confirms the outstanding recipient count and the decision to accept these refusals.
export function useContinueBroadcast(workspaceId: string) {
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const continueBroadcast = useResourceMutation({
    mutation: siteBroadcastsContinueMutation(),
    successMessage: t(($) => $.notifications.broadcastContinued),
    errorTitle: t(($) => $.alerts.broadcastContinueErrorTitle),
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
          path: { workspaceId, broadcastId: broadcast.id },
          body: { revision: broadcast.revision },
        }),
    })
}

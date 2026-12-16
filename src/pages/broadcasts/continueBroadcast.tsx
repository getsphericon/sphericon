import { useTranslation } from 'react-i18next'

import { siteBroadcastsContinueMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'

// Continue of a Broadcast held for its bounces (ADR 0269), from its report. The person has seen the
// figures and accepts them: the Broadcast is not held for them again, so the confirmation says so and
// names how many recipients it will go on to.
export function useContinueBroadcast(workspaceId: string) {
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const continueBroadcast = useResourceMutation({
    mutation: siteBroadcastsContinueMutation(),
    successMessage: t(($) => $.notifications.broadcastContinued),
    errorTitle: t(($) => $.alerts.broadcastContinueErrorTitle),
  })

  return (broadcast: { id: string; name: string; revision: number; left: number }) =>
    confirm({
      title: t(($) => $.broadcasts.continue.title, { name: broadcast.name }),
      description: t(($) => $.broadcasts.continue.description, { count: broadcast.left }),
      confirmLabel: t(($) => $.broadcasts.continue.confirm),
      cancelLabel: t(($) => $.broadcasts.continue.keep),
      onConfirm: () =>
        continueBroadcast.mutate({
          path: { workspaceId, id: broadcast.id },
          body: { revision: broadcast.revision },
        }),
    })
}

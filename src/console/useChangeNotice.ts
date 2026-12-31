import { useTranslation } from 'react-i18next'

import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'
import { useNotify } from '../hooks/useNotify.ts'

// The Staff console's actions answer 200 with whether anything changed, so a no-op says so
// instead of looking like a success.
export function useChangeNotice(changedMessage: string, unchangedMessage: string) {
  const { t } = useTranslation()
  const notify = useNotify()
  const feedback = useMutationFeedback()
  return (change: { changed: boolean }) => {
    if (change.changed) {
      feedback.success(changedMessage)
      return
    }
    notify({
      outcome: 'info',
      title: t(($) => $.console.unchangedTitle),
      message: unchangedMessage,
    })
  }
}

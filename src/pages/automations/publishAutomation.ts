import { useTranslation } from 'react-i18next'

import { useSiteAutomationsPublish } from '../../generated/site-orval/site-automations/site-automations.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { usePublishRefusal } from './usePublishRefusal.tsx'

// Publish of an Automation, from its list row, its report or its editor, once confirmed
// (usePublishReview): a refusal with a setting that fixes it links there (usePublishRefusal), any
// other is the status error toast.
export function usePublishAutomation(workspaceId: string) {
  const { t } = useTranslation()
  const actionFeedback = useMutationFeedback()
  const refused = usePublishRefusal(workspaceId)
  return useSiteAutomationsPublish({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.automationPublished)),
      onError: (error) => {
        if (!refused(error)) {
          actionFeedback.error(
            error,
            t(($) => $.alerts.automationStatusErrorTitle),
          )
        }
      },
    },
  })
}

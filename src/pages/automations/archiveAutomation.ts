import { useTranslation } from 'react-i18next'

import {
  useSiteAutomationsArchive,
  useSiteAutomationsUnarchive,
} from '../../generated/site-orval/site-automations/site-automations.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'

// Archive and Restore of an Automation (ADR 0100), from its list row or its page's menu.
export function useArchiveAutomation() {
  const { t } = useTranslation()
  const actionFeedback = useMutationFeedback()
  const archive = useSiteAutomationsArchive({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.automationArchived)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.automationArchiveErrorTitle),
        ),
    },
  })
  const restore = useSiteAutomationsUnarchive({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.automationRestored)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.automationRestoreErrorTitle),
        ),
    },
  })
  return { archive, restore }
}

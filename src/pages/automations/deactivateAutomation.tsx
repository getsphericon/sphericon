import { useTranslation } from 'react-i18next'

import { useSiteAutomationsDeactivate } from '../../generated/site-orval/site-automations/site-automations.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { DeactivateDescription } from './DeactivateDescription.tsx'

// Deactivate of an Automation (ADR 0212), from its list row or its page's menu. It cannot be undone
// by Publish: every active Enrollment ends at once, so the confirmation names how many, and the
// toast after it says how many the deactivation ended.
export function useDeactivateAutomation(workspaceId: string) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const confirm = useConfirmation()
  const deactivate = useSiteAutomationsDeactivate({
    mutation: {
      onSuccess: (off) =>
        actionFeedback.success(
          t(($) => $.notifications.automationDeactivated, { count: off.ended ?? 0 }),
        ),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.automationStatusErrorTitle),
        ),
    },
  })

  return {
    isPending: deactivate.isPending,
    deactivate: ({ id: automationId, name }: { id: string; name: string }) =>
      confirm({
        title: t(($) => $.automations.deactivateTitle),
        name,
        description: (
          <DeactivateDescription workspaceId={workspaceId} automationId={automationId} />
        ),
        confirmLabel: t(($) => $.automations.deactivate),
        onConfirm: () => deactivate.mutate({ workspaceId, automationId }),
      }),
  }
}

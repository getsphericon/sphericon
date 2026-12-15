import { useTranslation } from 'react-i18next'

import { siteAutomationsDeactivateMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { DeactivateDescription } from './DeactivateDescription.tsx'

// Deactivate of an Automation (ADR 0212), from its list row or its page's menu. It cannot be undone
// by Publish: every active Enrollment ends at once, so the confirmation names how many, and the
// toast after it says how many the deactivation ended.
export function useDeactivateAutomation(workspaceId: string) {
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const deactivate = useResourceMutation({
    mutation: siteAutomationsDeactivateMutation(),
    successMessage: (off) =>
      t(($) => $.notifications.automationDeactivated, { count: off.ended ?? 0 }),
    errorTitle: t(($) => $.alerts.automationStatusErrorTitle),
  })

  return {
    isPending: deactivate.isPending,
    deactivate: (automationId: string) =>
      confirm({
        title: t(($) => $.automations.deactivateTitle),
        description: (
          <DeactivateDescription workspaceId={workspaceId} automationId={automationId} />
        ),
        confirmLabel: t(($) => $.automations.deactivate),
        onConfirm: () => deactivate.mutate({ path: { workspaceId, id: automationId } }),
      }),
  }
}

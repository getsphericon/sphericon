import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { Route as privacyRoute } from '../routes/workspaces/$workspaceId/settings/privacy.tsx'
import { isConfirmationEmailRequiredError } from '../utils/apiErrors.ts'
import { confirmationEmailAnchor } from '../utils/settingAnchors.ts'
import { useLinkedRefusal } from './useLinkedRefusal.tsx'

// useConfirmationEmailRefusal takes the refusal of what needs the confirmation email (ADR 0428), the
// Publish of a form that asks for an email and the switch of the verified address rule, and links it to
// that setting. It leaves any other error to its caller.
export function useConfirmationEmailRefusal(workspaceId: string, title: string) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const refuse = useLinkedRefusal()

  return (error: unknown): boolean => {
    if (!isConfirmationEmailRequiredError(error)) {
      return false
    }
    refuse(error, {
      title,
      link: t(($) => $.settings.confirmationEmail.setUpLink),
      open: () =>
        void navigate({
          to: privacyRoute.to,
          params: { workspaceId },
          hash: confirmationEmailAnchor,
        }),
    })
    return true
  }
}

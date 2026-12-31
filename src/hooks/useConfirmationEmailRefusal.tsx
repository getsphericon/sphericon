import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import type { SiteWorkspaceResource } from '../generated/site-orval/models.ts'
import { Route as privacyRoute } from '../routes/workspaces/$workspaceId/settings/privacy.tsx'
import { isConfirmationEmailRequiredError } from '../utils/apiErrors.ts'
import { can } from '../utils/permissions.ts'
import { confirmationEmailAnchor } from '../utils/settingAnchors.ts'
import { useLinkedRefusal } from './useLinkedRefusal.tsx'

// useConfirmationEmailRefusal takes the refusal of what needs the confirmation email (ADR 0428), the
// Publish of a form that asks for an email and the switch of the verified address rule, and links it to
// that setting. It leaves any other error to its caller, and this one too for a person who may not open the
// setting: they read the refusal without a link.
export function useConfirmationEmailRefusal(
  workspace: Pick<SiteWorkspaceResource, 'id' | 'permissions'> | undefined,
  title: string,
) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const refuse = useLinkedRefusal()

  return (error: unknown): boolean => {
    if (
      !isConfirmationEmailRequiredError(error) ||
      !workspace ||
      !can(workspace, 'workspace:update')
    ) {
      return false
    }
    refuse(error, {
      title,
      link: t(($) => $.settings.confirmationEmail.setUpLink),
      open: () =>
        void navigate({
          to: privacyRoute.to,
          params: { workspaceId: workspace.id },
          hash: confirmationEmailAnchor,
        }),
    })
    return true
  }
}

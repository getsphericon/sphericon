import { useTranslation } from 'react-i18next'

import {
  siteWorkspacesLiftSecondFactorRequirementMutation,
  siteWorkspacesRequireSecondFactorMutation,
} from '../generated/site/@tanstack/react-query.gen.ts'
import { useWorkspaceSettingMutation } from './useWorkspaceSettingMutation.ts'

// useRequireSecondFactor switches a Workspace's Two-factor requirement (ADR 0020) on and
// refreshes the Workspace list, which carries the requirement and the signed-in User's grace.
// Owner and Admin only; the server refuses a Member.
export function useRequireSecondFactor() {
  return useWorkspaceSettingMutation({
    mutation: siteWorkspacesRequireSecondFactorMutation(),
    ...useRequirementTexts(),
  })
}

// useLiftSecondFactorRequirement switches the requirement off: the one operation a User the
// requirement withholds may still perform in the Workspace.
export function useLiftSecondFactorRequirement() {
  return useWorkspaceSettingMutation({
    mutation: siteWorkspacesLiftSecondFactorRequirementMutation(),
    ...useRequirementTexts(),
  })
}

// useRequirementTexts is what both switches tell the User.
function useRequirementTexts() {
  const { t } = useTranslation()
  return {
    successMessage: t(($) => $.secondFactorRequirement.saved),
    errorTitle: t(($) => $.secondFactorRequirement.errorTitle),
    forbiddenMessage: t(($) => $.secondFactorRequirement.forbidden),
  }
}

import { useTranslation } from 'react-i18next'

import {
  useSiteWorkspacesRequireSecondFactor,
  useSiteWorkspacesLiftSecondFactorRequirement,
} from '../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useMutationFeedback } from './useMutationFeedback.ts'

// useRequireSecondFactor switches a Workspace's Two-factor requirement (ADR 0020) on and
// refreshes the Workspace list, which carries the requirement and the signed-in User's grace.
// Owner and Admin only; the server refuses a Member.
export function useRequireSecondFactor() {
  return useSiteWorkspacesRequireSecondFactor({ mutation: useRequirementFeedback() })
}

// useLiftSecondFactorRequirement switches the requirement off: the one operation a User the
// requirement withholds may still perform in the Workspace.
export function useLiftSecondFactorRequirement() {
  return useSiteWorkspacesLiftSecondFactorRequirement({ mutation: useRequirementFeedback() })
}

// useRequirementFeedback is what both switches tell the User.
function useRequirementFeedback() {
  const { t } = useTranslation()
  const feedback = useMutationFeedback()
  return {
    onSuccess: () => feedback.success(t(($) => $.secondFactorRequirement.saved)),
    onError: (error: unknown) =>
      feedback.error(
        error,
        t(($) => $.secondFactorRequirement.errorTitle),
      ),
  }
}

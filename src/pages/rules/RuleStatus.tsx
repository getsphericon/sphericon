import { useTranslation } from 'react-i18next'

import { StatusIndicator } from '../../components/StatusIndicator.tsx'
import type { StatusType } from '../../components/StatusIndicator.tsx'
import type { SiteRuleResource, SiteRuleState } from '../../generated/site-orval/models.ts'

const STATE_TYPES: Record<SiteRuleState, StatusType> = {
  draft: 'notStarted',
  active: 'success',
  inactive: 'stopped',
}

// The one status of a Rule (docs/standards/ui.md, "Status and its details"), as an Automation's:
// Draft until it is first published, then Active or Inactive. Unpublished changes above the live
// version are not a status of their own: the Rule still runs its live version, so they open as
// its details where `withDraftDetails` asks for them (the list; the Rule's page has its own
// controls).
export function RuleStatus({
  rule,
  withDraftDetails = false,
}: {
  // contractcopy-ignore-next-line -- these are resource property names, not Path preview version values.
  rule: Pick<SiteRuleResource, 'activityState' | 'live' | 'draft'>
  withDraftDetails?: boolean
}) {
  const { t } = useTranslation()
  const state: SiteRuleState = rule.live === null ? 'draft' : rule.activityState
  const pending = rule.live !== null && rule.draft !== null
  return (
    <StatusIndicator
      type={STATE_TYPES[state]}
      details={withDraftDetails && pending ? [t(($) => $.rules.pendingDetails)] : []}
    >
      {t(($) => $.rules.state[state])}
    </StatusIndicator>
  )
}

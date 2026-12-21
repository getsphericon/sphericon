import { useTranslation } from 'react-i18next'

import { DetailsBadge } from '../../components/DetailsBadge.tsx'
import type {
  SiteAutomationResource,
  SiteAutomationState as AutomationState,
} from '../../generated/site-orval/models.ts'

const STATE_COLORS: Record<AutomationState, string> = {
  draft: 'gray',
  active: 'teal',
  inactive: 'orange',
}

// Yellow, the color of Needs attention, which lists the same fact; orange is Inactive's.
const HOLD_COLOR = 'yellow'

// The one status of an Automation (docs/standards/ui.md, "Status and its details"): Draft until it
// is first published, then Active or Inactive, and Can't send in place of Active while a send would
// be held (ADR 0209), with the reason in its details. Unpublished changes above the live version are not
// a status of their own: the automation still runs its live version, so they open as the badge's
// details where `withDraftDetails` asks for them (the list; the detail page has its own controls).
export function AutomationStateBadge({
  automation,
  withDraftDetails = false,
}: {
  // contractcopy-ignore-next-line -- these are resource property names, not Path preview version values.
  automation: Pick<SiteAutomationResource, 'activityState' | 'live' | 'draft' | 'holdReason'>
  withDraftDetails?: boolean
}) {
  const { t } = useTranslation()
  const state: AutomationState = automation.live === null ? 'draft' : automation.activityState
  const pending = automation.live !== null && automation.draft !== null
  const hold = automation.holdReason
  const details = [
    ...(hold === null ? [] : [t(($) => $.automations.holdDetails[hold])]),
    ...(withDraftDetails && pending ? [t(($) => $.automations.pendingDetails)] : []),
  ]
  return (
    <DetailsBadge
      variant="light"
      color={hold === null ? STATE_COLORS[state] : HOLD_COLOR}
      details={details}
    >
      {hold === null ? t(($) => $.automations.state[state]) : t(($) => $.automations.cannotSend)}
    </DetailsBadge>
  )
}

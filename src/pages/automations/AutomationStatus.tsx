import { useTranslation } from 'react-i18next'

import { StatusIndicator } from '../../components/StatusIndicator.tsx'
import type { StatusType } from '../../components/StatusIndicator.tsx'
import type {
  SiteAutomationResource,
  SiteAutomationState as AutomationState,
} from '../../generated/site-orval/models.ts'

const STATE_TYPES: Record<AutomationState, StatusType> = {
  draft: 'notStarted',
  active: 'success',
  inactive: 'stopped',
}

// The one status of an Automation (docs/standards/ui.md, "Status and its details"): Draft until it
// is first published, then Active or Inactive, and Can't send in place of Active while a send would
// be held (ADR 0209), with the reason in its details. Unpublished changes above the live version are not
// a status of their own: the automation still runs its live version, so they open as its
// details where `withDraftDetails` asks for them (the list; the detail page has its own controls).
export function AutomationStatus({
  automation,
  withDraftDetails = false,
}: {
  automation: Pick<
    SiteAutomationResource,
    // contractcopy-ignore-next-line -- these are resource property names, not Path preview version values.
    'activityState' | 'live' | 'draft' | 'holdReason' | 'templateHold' | 'templateHolds'
  >
  withDraftDetails?: boolean
}) {
  const { t } = useTranslation()
  const state: AutomationState = automation.live === null ? 'draft' : automation.activityState
  const pending = automation.live !== null && automation.draft !== null
  // The list answers the hold of its row; a read for the editor answers the held steps instead.
  const held = automation.templateHolds?.[0]?.standing
  const hold = automation.holdReason ?? (held ? 'template_unavailable' : null)
  const standing = automation.templateHold ?? held
  const details = [
    ...(hold === null ? [] : [t(($) => $.automations.holdDetails[hold])]),
    ...(hold !== null && standing ? [t(($) => $.templateHoldStandings[standing])] : []),
    ...(withDraftDetails && pending ? [t(($) => $.automations.pendingDetails)] : []),
  ]
  return (
    <StatusIndicator type={hold === null ? STATE_TYPES[state] : 'warning'} details={details}>
      {hold === null ? t(($) => $.automations.state[state]) : t(($) => $.automations.cannotSend)}
    </StatusIndicator>
  )
}

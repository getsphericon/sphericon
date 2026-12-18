import type { TFunction } from 'i18next'

import {
  siteAutomationsPublishMutation,
  siteAutomationsRevertMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteAutomationResource } from '../../generated/site/types.gen.ts'

// What DraftControls runs for an Automation on its detail page (ADR 0065): its Publish and Revert
// and the messages they show.
export function automationDraftActions(t: TFunction) {
  return {
    publishMutation: siteAutomationsPublishMutation(),
    revertMutation: siteAutomationsRevertMutation(),
    messages: {
      published: t(($) => $.notifications.automationPublished),
      reverted: t(($) => $.notifications.automationReverted),
      errorTitle: t(($) => $.alerts.automationStatusErrorTitle),
    },
  }
}

export function publishUnavailableFor(t: TFunction, automation: SiteAutomationResource) {
  if ((automation.draft ?? automation.live)?.trigger.kind === 'segment') {
    return t(($) => $.automations.segment.publishUnavailable)
  }
  return undefined
}

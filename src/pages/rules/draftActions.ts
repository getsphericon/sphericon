import type { TFunction } from 'i18next'

import {
  siteRulesPublishMutation,
  siteRulesRevertMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'

// What DraftControls runs for a Rule on its detail page (ADR 0065): its Publish and Revert, with
// the messages its edit page shows for them.
export function ruleDraftActions(t: TFunction) {
  return {
    publishMutation: siteRulesPublishMutation(),
    revertMutation: siteRulesRevertMutation(),
    messages: {
      published: t(($) => $.notifications.rulePublished),
      reverted: t(($) => $.notifications.ruleReverted),
      errorTitle: t(($) => $.alerts.ruleStatusErrorTitle),
    },
  }
}

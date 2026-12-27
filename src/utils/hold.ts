import type { TFunction } from 'i18next'

import type { HoldReason, TemplateHoldStanding } from '../generated/site-orval/models.ts'

// holdExplanation is what lifts a hold of the given reason (Outbound send, ADR 0015), in words: a
// held Broadcast and an Automation that cannot send say the same. A hold for a WhatsApp template
// says besides whether it waits for Meta or for another template (ADR 0079).
export function holdExplanation(
  t: TFunction,
  reason: HoldReason,
  templateHold?: TemplateHoldStanding | null,
): string {
  const explanation = t(($) => $.holdReasons[reason])
  return templateHold
    ? `${explanation} ${t(($) => $.templateHoldStandings[templateHold])}`
    : explanation
}

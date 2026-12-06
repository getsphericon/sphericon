import { expect, test } from 'vitest'

import en from '../locales/en/translation.json' with { type: 'json' }

function entries(node: unknown, path: string[] = []): [string, string][] {
  if (typeof node === 'string') {
    return [[path.join('.'), node]]
  }
  if (typeof node !== 'object' || node === null) {
    return []
  }
  return Object.entries(node).flatMap(([key, child]) => entries(child, [...path, key]))
}

// A quantity a string prints is `{{count, number}}` (#1022, ADR 0096): bare, it is written in the
// Instance's language whatever Regional format the User chose.
test('a count in a string is always written with the number format', () => {
  const bare = entries(en).filter(([, text]) => text.includes('{{count}}'))

  expect(bare.map(([key]) => key)).toEqual([])
})

// A string of one sentence has no end period; a string of two or more ends each with one
// (docs/standards/ui.md, "Writing"). These keys are shown in one paragraph with another sentence,
// so they keep theirs: a hold reason before broadcasts.hold.description (BroadcastHold), the
// suspension's sentences (WorkspaceLayout), a tracking domain's removal and its promotion
// (TrackingDomainSection), the revenue of another currency before its link (RevenueBlock), and an
// integration's secret hint before secretKeep (integrationFields), the machine opens' figure
// and retention (MachineOpensLine), and an Automation's sentence after the hold reason it starts with
// (the Needs attention page).
const joined = [
  /^holdReasons\./,
  /^broadcasts\.hold\.description$/,
  /^workspaceSuspension\.(description|reason|appealSupport|appealAdmin)$/,
  /^settings\.trackingDomain\.(removeRetires|removeDeletes|removePromotes)$/,
  /^overview\.revenue\.otherCurrency_/,
  /^settings\.integrations\.fields\.(tokenHint|authTokenHint|authTokenSendsHint|secretKeep)$/,
  /^openFigure\.(unavailable|retainedDays_|retainedForever)/,
  /^attention\.kinds\.automationCannotSend\.detailWithReason$/,
]
const sentenceEnd = /[.!?]["”)>]*\s/

test('a string of one sentence has no end period', () => {
  const periods = entries(en).filter(
    ([key, text]) =>
      text.endsWith('.') &&
      !sentenceEnd.test(text.slice(0, -1)) &&
      !joined.some((pattern) => pattern.test(key)),
  )

  expect(periods.map(([key]) => key)).toEqual([])
})

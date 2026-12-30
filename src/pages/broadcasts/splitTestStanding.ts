import type { SiteBroadcastState } from '../../generated/site-orval/models.ts'

type Test = Pick<SiteBroadcastState, 'testEndsAt' | 'winnerVariantId' | 'winnerVerdict'>

// What the report says of a Split test (ADR 0152).
interface SplitTestStanding {
  // How its Winner was picked, and which Variant that is, by its place; null while none is.
  outcome: { verdict: NonNullable<Test['winnerVerdict']>; place: number } | null
  // The Variant named the winner: only where the lead was significant or a person picked it.
  named: string | null
  // When its window ends or ended; null before that is known, and after a pick by hand, which ends
  // the test early, so the window's end says nothing of it.
  window: { ended: boolean; at: string } | null
}

export function splitTestStanding(test: Test, variantIds: readonly string[]): SplitTestStanding {
  const { testEndsAt, winnerVariantId, winnerVerdict } = test
  const place = winnerVariantId === null ? -1 : variantIds.indexOf(winnerVariantId)
  return {
    outcome: winnerVerdict === null || place < 0 ? null : { verdict: winnerVerdict, place },
    named: winnerVerdict === 'no_significant_winner' ? null : winnerVariantId,
    window:
      testEndsAt === null || winnerVerdict === 'picked_by_hand'
        ? null
        : { ended: winnerVerdict !== null, at: testEndsAt },
  }
}

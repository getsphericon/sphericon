import { Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { DeferralCauseCount, SkippedReasonCount } from '../generated/site-orval/models.ts'
import { useFormat } from '../hooks/useFormat.ts'

interface Labelled {
  label: string
  count: number
}

// The non-zero counts of a figure by Skipped reason or by Deferral cause, one dimmed line each,
// under the figure in a table cell; nothing while all are zero. The closed lists name every reason
// and cause (ADR 0178), most of them at zero.
export function OutcomeLines({
  skippedByReason,
  waitingByCause,
}: {
  skippedByReason?: SkippedReasonCount[]
  waitingByCause?: DeferralCauseCount[]
}) {
  const { t } = useTranslation()
  return (
    <CountLines
      counts={[
        ...(skippedByReason ?? []).map(({ reason, count }) => ({
          label: t(($) => $.outcomes.skippedReason[reason]),
          count,
        })),
        ...(waitingByCause ?? []).map(({ cause, count }) => ({
          label: t(($) => $.outcomes.deferralCause[cause]),
          count,
        })),
      ]}
    />
  )
}

// Labelled counts as dimmed lines of a table cell; a zero count shows nothing.
export function CountLines({ counts }: { counts: Labelled[] }) {
  const { formatNumber } = useFormat()
  return counts
    .filter(({ count }) => count > 0)
    .map(({ label, count }) => (
      <Text key={label} size="xs" c="dimmed">
        {label}: {formatNumber(count)}
      </Text>
    ))
}

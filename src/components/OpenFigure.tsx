import { Badge, Tooltip } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { OpenCount, OpenRate } from '../generated/site/types.gen.ts'
import { useFormat } from '../hooks/useFormat.ts'
import { useOpenFigureConfidence } from '../hooks/useOpenFigureConfidence.ts'

// A comparison shows the earlier figure and the change since, in percentage points for rates.
export function OpenFigure({
  figure,
  percent = false,
  changeTo,
}: {
  figure: OpenCount | OpenRate
  percent?: boolean
  changeTo?: OpenCount | OpenRate | undefined
}) {
  const { t } = useTranslation()
  const { formatNumber, formatPercent, formatPointChange, formatChange } = useFormat()
  const { confidence, value } = figure
  let change: string | null = null
  if (changeTo) {
    change = percent
      ? t(($) => $.overview.pointChange, { change: formatPointChange(changeTo.value, value) })
      : formatChange(changeTo.value, value)
  }
  const confidenceLabel = useOpenFigureConfidence()
  return (
    <>
      <span>{percent ? formatPercent(value) : formatNumber(value)}</span>
      {change === null ? null : ` (${change})`}{' '}
      <Tooltip
        label={t(($) => $.openFigure.explanation)}
        events={{ hover: true, focus: true, touch: true }}
      >
        <Badge
          component="span"
          size="xs"
          variant="light"
          color="gray"
          tabIndex={0}
          aria-label={t(($) => $.openFigure.explanation)}
        >
          {confidenceLabel(confidence)}
        </Badge>
      </Tooltip>
    </>
  )
}

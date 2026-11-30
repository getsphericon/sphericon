import { Badge, Tooltip } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { OpenCount, OpenRate } from '../generated/site/types.gen.ts'
import { useFormat } from '../hooks/useFormat.ts'
import { useOpenFigureConfidence } from '../hooks/useOpenFigureConfidence.ts'

// A comparison displays the earlier rate and its change in percentage points under the same mark.
export function OpenFigure({
  figure,
  percent = false,
  changeTo,
}: {
  figure: OpenCount | OpenRate
  percent?: boolean
  changeTo?: OpenRate | undefined
}) {
  const { t } = useTranslation()
  const { formatNumber, formatPercent, formatPointChange } = useFormat()
  const { confidence, value } = figure
  const confidenceLabel = useOpenFigureConfidence()
  return (
    <>
      <span>{percent ? formatPercent(value) : formatNumber(value)}</span>
      {changeTo && (
        <>
          {' '}
          ({t(($) => $.overview.pointChange, { change: formatPointChange(changeTo.value, value) })})
        </>
      )}{' '}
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

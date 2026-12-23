import { Badge, Box, Tooltip, VisuallyHidden } from '@mantine/core'
import { IconInfoCircle } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import type { OpenCount, OpenRate } from '../../generated/site-orval/models.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Icon } from '../Icon.tsx'
import { useOpenFigureConfidence } from './useOpenFigureConfidence.ts'

// A comparison shows the earlier figure and the change since, in percentage points for rates.
// `compact` marks the figure with an icon instead of the labelled badge, for a figure set large or
// in a narrow table cell, where the badge would crowd or cut it: the icon is named by the
// confidence and explains it in its tooltip, as the badge does.
export function OpenFigure({
  figure,
  percent = false,
  changeTo,
  compact = false,
}: {
  figure: OpenCount | OpenRate
  percent?: boolean
  changeTo?: OpenCount | OpenRate | undefined
  compact?: boolean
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
  const explanation = t(($) => $.openFigure.explanation)
  return (
    <>
      <span>{percent ? formatPercent(value) : formatNumber(value)}</span>
      {change === null ? null : ` (${change})`}{' '}
      {/* It opens on a touch too, unlike Mantine's default: the explanation has no other place, and
          a phone has no hover to reach it by. */}
      <Tooltip
        label={explanation}
        multiline
        w={260}
        events={{ hover: true, focus: true, touch: true }}
      >
        {compact ? (
          <Box component="span" tabIndex={0} c="dimmed" display="inline-flex">
            <Icon icon={IconInfoCircle} size={12} />
            <VisuallyHidden>{confidenceLabel(confidence)}</VisuallyHidden>
          </Box>
        ) : (
          <Badge
            component="span"
            size="xs"
            variant="light"
            color="gray"
            tabIndex={0}
            aria-label={explanation}
          >
            {confidenceLabel(confidence)}
          </Badge>
        )}
      </Tooltip>
    </>
  )
}

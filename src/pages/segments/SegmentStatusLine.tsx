import { Badge, Text, Tooltip } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { StatusLine, StatusLineValue } from '../../components/StatusLine.tsx'
import type { SiteSegmentResource } from '../../generated/site/types.gen.ts'
import { useEventActionLabel } from '../../hooks/useEventActionLabel.ts'
import { useFormat, useTimeZone } from '../../hooks/useFormat.ts'
import { conditionText } from './conditionText.ts'

// A Segment's status line, on its page and its edit page (docs/standards/ui.md, "Page header"):
// Archived while it is archived (ADR 0100), then its Condition in words, so the page says whom it
// holds without the editor, and when it last changed. A long Condition shrinks to the line's free width,
// cut to two lines, and shows whole on hover.
export function SegmentStatusLine({
  segment,
}: {
  segment: Pick<SiteSegmentResource, 'archivedAt' | 'condition' | 'updatedAt'>
}) {
  const { t } = useTranslation()
  const labelOf = useEventActionLabel()
  const { formatDay, formatNumber, formatMoney } = useFormat()
  const timeZone = useTimeZone()
  const text = conditionText(
    { t, labelOf, formatDay, formatNumber, formatMoney, timeZone },
    segment.condition,
  )
  return (
    <StatusLine
      status={
        segment.archivedAt ? (
          <Badge variant="light" color="gray">
            {t(($) => $.archive.archived)}
          </Badge>
        ) : null
      }
      updatedAt={segment.updatedAt}
    >
      <Tooltip label={text} multiline maw={480}>
        <Text size="sm" lineClamp={2} flex="0 1 auto" miw={0}>
          {t(($) => $.segments.conditionLabel)} <StatusLineValue>{text}</StatusLineValue>
        </Text>
      </Tooltip>
    </StatusLine>
  )
}

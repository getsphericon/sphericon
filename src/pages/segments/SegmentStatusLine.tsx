import { Badge } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { StatusLine } from '../../components/StatusLine.tsx'
import type { SiteSegmentResource } from '../../generated/site/types.gen.ts'

// A Segment's status line, on its page and its edit page (docs/standards/ui.md, "Page header"):
// Archived while it is archived (ADR 0100), and when it last changed.
export function SegmentStatusLine({
  segment,
}: {
  segment: Pick<SiteSegmentResource, 'archivedAt' | 'updatedAt'>
}) {
  const { t } = useTranslation()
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
    />
  )
}

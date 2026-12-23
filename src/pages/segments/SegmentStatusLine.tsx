import { useTranslation } from 'react-i18next'

import { StatusIndicator } from '../../components/StatusIndicator.tsx'
import { StatusLine } from '../../components/StatusLine.tsx'
import type { SiteSegmentResource } from '../../generated/site-orval/models.ts'

// A Segment's status line, on its page and its edit page (docs/standards/ui.md, "Page header"):
// Archived while it is archived (ADR 0100), then when it last changed. Its Condition is not on the
// line: a long one does not fit it, and the page shows it whole in its versions and its editor.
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
          <StatusIndicator type="stopped">{t(($) => $.archive.archived)}</StatusIndicator>
        ) : null
      }
      updatedAt={segment.updatedAt}
    />
  )
}

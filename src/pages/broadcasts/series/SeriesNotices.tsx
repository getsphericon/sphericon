import { Alert, Stack } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { SiteBroadcastSeriesState } from '../../../generated/site-orval/models.ts'
import { useFormat } from '../../../hooks/useFormat.ts'

// What a member should know of a series before its next issue, on its page and in its editor: its feed
// does not read, and its Segment was changed after the Publish that pinned it, which no issue follows
// until the series is published again (ADR 0316).
export function SeriesNotices({
  series,
}: {
  series: Pick<SiteBroadcastSeriesState, 'feedUnreadableSince' | 'liveSegment'>
}) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const { feedUnreadableSince, liveSegment } = series
  const behind = liveSegment !== null && liveSegment.latestVersion > liveSegment.segmentVersion
  if (feedUnreadableSince === null && !behind) {
    return null
  }
  return (
    <Stack gap="xs">
      {feedUnreadableSince !== null && (
        <Alert color="red" title={t(($) => $.broadcastSeries.notices.feedTitle)}>
          {t(($) => $.broadcastSeries.notices.feed, { since: formatDateTime(feedUnreadableSince) })}
        </Alert>
      )}
      {behind && (
        <Alert color="yellow" title={t(($) => $.broadcastSeries.notices.segmentTitle)}>
          {t(($) => $.broadcastSeries.notices.segment, {
            version: liveSegment.segmentVersion,
            latest: liveSegment.latestVersion,
          })}
        </Alert>
      )}
    </Stack>
  )
}

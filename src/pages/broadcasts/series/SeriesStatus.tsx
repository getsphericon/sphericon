import { useTranslation } from 'react-i18next'

import { StatusIndicator } from '../../../components/StatusIndicator.tsx'
import type { SiteBroadcastSeriesState } from '../../../generated/site-orval/models.ts'

// The one status of a series (docs/standards/ui.md, "Status and its details"), as an Automation's:
// Archived, Draft until it is first published, then Active or Inactive. Where `withDraftDetails` asks
// (the list; the pages have their own controls), unpublished changes open as its details.
export function SeriesStatus({
  series,
  withDraftDetails = false,
}: {
  series: Pick<
    SiteBroadcastSeriesState,
    'activityState' | 'liveVersion' | 'draftVersion' | 'archivedAt'
  >
  withDraftDetails?: boolean
}) {
  const { t } = useTranslation()
  if (series.archivedAt !== null) {
    return <StatusIndicator type="stopped">{t(($) => $.archive.archived)}</StatusIndicator>
  }
  if (series.liveVersion === null) {
    return (
      <StatusIndicator type="notStarted">{t(($) => $.broadcastSeries.state.draft)}</StatusIndicator>
    )
  }
  const pending = withDraftDetails && series.draftVersion !== null
  return (
    <StatusIndicator
      type={series.activityState === 'active' ? 'success' : 'stopped'}
      details={pending ? [t(($) => $.broadcastSeries.pendingDetails)] : []}
    >
      {t(($) => $.broadcastSeries.state[series.activityState])}
    </StatusIndicator>
  )
}

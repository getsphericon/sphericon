import { Badge } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { siteAttentionGetOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteEventSourceResource } from '../../../generated/site/types.gen.ts'

// The one status of an Event source: an adapter that is gone comes before a platform that went
// quiet. A source without a Key is disconnected, as is a platform never connected.
export function EventSourceStatus({
  workspaceId,
  source,
  available,
}: {
  workspaceId: string
  source: SiteEventSourceResource | undefined
  available: boolean
}) {
  const { t } = useTranslation()
  const connected = source !== undefined && source.keyPrefix !== null
  const { data: quiet } = useQuery({
    ...siteAttentionGetOptions({ path: { workspaceId } }),
    enabled: connected,
    select: (report) =>
      report.items.some(
        (item) =>
          item.kind === 'eventSourceQuiet' &&
          item.subject?.type === 'eventSource' &&
          item.subject.id === source?.id,
      ),
  })
  if (!connected) {
    return (
      <Badge variant="light" color="gray">
        {t(($) => $.settings.eventSources.notConnected)}
      </Badge>
    )
  }
  if (!available) {
    return (
      <Badge variant="light" color="yellow">
        {t(($) => $.settings.eventSources.unavailable)}
      </Badge>
    )
  }
  return quiet ? (
    <Badge variant="light" color="yellow">
      {t(($) => $.settings.eventSources.quiet)}
    </Badge>
  ) : (
    <Badge variant="light" color="teal">
      {t(($) => $.settings.eventSources.connected)}
    </Badge>
  )
}

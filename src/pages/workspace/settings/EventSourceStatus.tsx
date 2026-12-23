import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { StatusIndicator } from '../../../components/StatusIndicator.tsx'
import type { SiteEventSourceResource } from '../../../generated/site-orval/models.ts'
import { getSiteAttentionGetQueryOptions } from '../../../generated/site-orval/site-attention/site-attention.ts'

// The status of an Event source input. Adapter availability takes precedence over silence.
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
  const archived = source !== undefined && source.archivedAt !== null
  const disabled = source?.enabled === false
  const connected = source !== undefined && source.keyPrefix !== null
  const { data: quiet } = useQuery({
    ...getSiteAttentionGetQueryOptions(workspaceId),
    enabled: connected && !archived && !disabled,
    select: (report) =>
      report.items.some(
        (item) =>
          item.kind === 'eventSourceQuiet' &&
          item.subject?.type === 'eventSource' &&
          item.subject.inputId === source?.inputId,
      ),
  })
  if (archived || disabled) {
    return (
      <StatusIndicator type="stopped">
        {archived
          ? t(($) => $.settings.eventSources.archived)
          : t(($) => $.settings.eventSources.disabled)}
      </StatusIndicator>
    )
  }
  if (!connected) {
    return (
      <StatusIndicator type="notStarted">
        {t(($) => $.settings.eventSources.notConnected)}
      </StatusIndicator>
    )
  }
  if (!available) {
    return (
      <StatusIndicator type="warning">
        {t(($) => $.settings.eventSources.unavailable)}
      </StatusIndicator>
    )
  }
  return quiet ? (
    <StatusIndicator type="warning">{t(($) => $.settings.eventSources.quiet)}</StatusIndicator>
  ) : (
    <StatusIndicator type="success">{t(($) => $.settings.eventSources.connected)}</StatusIndicator>
  )
}

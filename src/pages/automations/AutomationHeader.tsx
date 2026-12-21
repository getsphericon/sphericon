import { Text } from '@mantine/core'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { EventActionName } from '../../components/EventActionName.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { useResourceKind } from '../../components/resourceKind.tsx'
import { SegmentName } from '../../components/segments/SegmentName.tsx'
import { StatusLine, StatusLineValue } from '../../components/StatusLine.tsx'
import type {
  AutomationVersion,
  SiteAutomationResource,
} from '../../generated/site-orval/models.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { AutomationStateBadge } from './AutomationStateBadge.tsx'

// The live version on the status line, in words: its number, what enrolls a contact and its goal,
// the events by name rather than as badges.
function LiveVersionLine({ version }: { version: AutomationVersion }) {
  const { t } = useTranslation()
  return (
    <>
      <Text size="sm">{t(($) => $.automations.liveVersion, { number: version.number })}</Text>
      {version.trigger.kind === 'event' ? (
        <Text size="sm">
          {t(($) => $.automations.report.enrollsOn)}{' '}
          <StatusLineValue>
            <EventActionName action={version.trigger.selection.action} />
          </StatusLineValue>
        </Text>
      ) : null}
      {version.trigger.kind === 'segment' && <SegmentName segment={version.trigger.segment} />}
      {version.trigger.kind === 'date' && (
        <Text size="sm">{t(($) => $.automations.report.enrollsOnDate)}</Text>
      )}
      {version.goalEvent === null ? null : (
        <Text size="sm">
          {t(($) => $.automations.report.goal)}{' '}
          <StatusLineValue>
            <EventActionName action={version.goalEvent.selection.action} />
          </StatusLineValue>
        </Text>
      )}
    </>
  )
}

// The header of an Automation's builder and report, and its status line under it: its status, what
// its live version does and when it last changed (docs/standards/ui.md, "Page header").
export function AutomationHeader({
  automation,
  children,
}: {
  automation: SiteAutomationResource
  children?: ReactNode
}) {
  const { t } = useTranslation()
  const kind = useResourceKind('automation')
  const { formatDateTime } = useFormat()
  const observation = automation.segmentObservation
  return (
    <>
      <PageHeader title={automation.name} kind={kind}>
        {children}
      </PageHeader>
      <StatusLine
        status={<AutomationStateBadge automation={automation} />}
        updatedAt={automation.updatedAt}
      >
        {automation.live ? (
          <LiveVersionLine version={automation.live} />
        ) : (
          <Text size="sm">{t(($) => $.draft.notPublished)}</Text>
        )}
        {observation && !observation.observedAt && (
          <Text size="sm">{t(($) => $.automations.segment.initializing)}</Text>
        )}
        {observation?.gapAt && (
          <Text size="sm">
            {t(($) => $.automations.segment.gap, { at: formatDateTime(observation.gapAt) })}
          </Text>
        )}
      </StatusLine>
    </>
  )
}

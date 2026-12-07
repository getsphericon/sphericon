import { Skeleton } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { AnchorLink } from '../../components/RouterLink.tsx'
import {
  siteAutomationsGetOptions,
  siteBroadcastsGetOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { EntityId, OptOutMessage, SendingSource } from '../../generated/site/types.gen.ts'
import { Route as automationReportRoute } from '../../routes/workspaces/$workspaceId/automations/$automationId/report.tsx'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'

// The names a Contact's consent read gives by id (ADR 0141): a Sending source and the message an
// opt-out answered name their Automation or Broadcast by its id, and the section reads each by it
// and links to its report. Each name is read on its own, so one that fails to load shows a dash and
// leaves the rest of the section in place.

interface Named {
  workspaceId: string
}

// SendingSourceName names what an opt-out left as the Workspace names it: everything, all
// Broadcasts, or the Automation, a link to its report.
export function SendingSourceName({ workspaceId, source }: Named & { source: SendingSource }) {
  const { t } = useTranslation()
  if (source.kind === 'everything') {
    return t(($) => $.contacts.sendingSourceEverything)
  }
  if (source.kind === 'broadcasts') {
    return t(($) => $.contacts.sendingSourceBroadcasts)
  }
  // The contract sets the id exactly on an Automation's source; without one there is nothing to name.
  return source.automationId === undefined ? (
    '—'
  ) : (
    <AutomationLink workspaceId={workspaceId} id={source.automationId} />
  )
}

// OptOutMessageLink names the message an opt-out answered by the Broadcast or the Automation that
// sent it, a link to its report.
export function OptOutMessageLink({ workspaceId, message }: Named & { message: OptOutMessage }) {
  if (message.broadcastId !== null) {
    return <BroadcastLink workspaceId={workspaceId} id={message.broadcastId} />
  }
  if (message.automationId !== null) {
    return <AutomationLink workspaceId={workspaceId} id={message.automationId} />
  }
  return '—'
}

const pendingName = <Skeleton height={12} width={96} radius="sm" display="inline-block" />

function AutomationLink({ workspaceId, id }: Named & { id: EntityId }) {
  const automation = useQuery(siteAutomationsGetOptions({ path: { workspaceId, id } }))
  if (automation.isPending) {
    return pendingName
  }
  if (automation.isError) {
    return '—'
  }
  return (
    <AnchorLink to={automationReportRoute.to} params={{ workspaceId, automationId: id }}>
      {automation.data.name}
    </AnchorLink>
  )
}

function BroadcastLink({ workspaceId, id }: Named & { id: EntityId }) {
  const broadcast = useQuery(siteBroadcastsGetOptions({ path: { workspaceId, id } }))
  if (broadcast.isPending) {
    return pendingName
  }
  if (broadcast.isError) {
    return '—'
  }
  return (
    <AnchorLink
      to={broadcastRoutes[broadcast.data.channel].report}
      params={{ workspaceId, broadcastId: id }}
    >
      {broadcast.data.name}
    </AnchorLink>
  )
}

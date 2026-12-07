import { Skeleton } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../components/QueryBoundary.tsx'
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
    '-'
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
  return '-'
}

const pendingName = <Skeleton height={12} width={96} radius="sm" display="inline-block" />
const noName = <span>{'-'}</span>

// NameBoundary holds the load states of one name: a short skeleton while it loads, and a dash in
// place of the alert when it fails, so the failure stays in its cell: the alert's title is never
// shown.
function NameBoundary({ children }: { children: ReactNode }) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={pendingName}
      errorTitle={t(($) => $.alerts.loadErrorTitle)}
      renderError={() => noName}
    >
      {children}
    </QueryBoundary>
  )
}

function AutomationLink(props: Named & { id: EntityId }) {
  return (
    <NameBoundary>
      <AutomationName {...props} />
    </NameBoundary>
  )
}

function AutomationName({ workspaceId, id }: Named & { id: EntityId }) {
  const automation = useSuspenseQuery(siteAutomationsGetOptions({ path: { workspaceId, id } })).data
  return (
    <AnchorLink to={automationReportRoute.to} params={{ workspaceId, automationId: id }}>
      {automation.name}
    </AnchorLink>
  )
}

function BroadcastLink(props: Named & { id: EntityId }) {
  return (
    <NameBoundary>
      <BroadcastName {...props} />
    </NameBoundary>
  )
}

function BroadcastName({ workspaceId, id }: Named & { id: EntityId }) {
  const broadcast = useSuspenseQuery(siteBroadcastsGetOptions({ path: { workspaceId, id } })).data
  return (
    <AnchorLink
      to={broadcastRoutes[broadcast.channel].report}
      params={{ workspaceId, broadcastId: id }}
    >
      {broadcast.name}
    </AnchorLink>
  )
}

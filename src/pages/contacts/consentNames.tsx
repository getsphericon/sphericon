import { useTranslation } from 'react-i18next'

import { AnchorLink } from '../../components/RouterLink.tsx'
import type {
  ContactConsent,
  EntityId,
  OptOutMessage,
  SendingSource,
} from '../../generated/site-orval/models.ts'
import { Route as automationReportRoute } from '../../routes/workspaces/$workspaceId/automations_/$automationId/report.tsx'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'

// The names a Contact's consent read gives by id (ADR 0141): a Sending source and the message an
// opt-out answered name their Automation or Broadcast by its id, and the read lists each with its
// name, so the section links to its report without reading it. One the read does not list (gone
// since) shows a dash.

// The Automations, Broadcasts and Topics of the consent read, the names its ids are shown by.
export type ConsentNames = Pick<ContactConsent, 'automations' | 'broadcasts' | 'topics'>

interface Named {
  workspaceId: string
  names: ConsentNames
}

// SendingSourceName names what an opt-out left as the Workspace names it: everything, all
// Broadcasts, or the Automation, a link to its report.
export function SendingSourceName({ source, names, ...named }: Named & { source: SendingSource }) {
  const { t } = useTranslation()
  if (source.kind === 'everything') {
    return t(($) => $.contacts.sendingSourceEverything)
  }
  if (source.kind === 'broadcasts') {
    return t(($) => $.contacts.sendingSourceBroadcasts)
  }
  if (source.kind === 'topic') {
    // The contract sets topicId exactly on a Topic's source; a Topic is named, not linked.
    return names.topics.find((topic) => topic.id === source.topicId)?.name ?? '-'
  }
  // The contract sets the id exactly on an Automation's source; without one there is nothing to name.
  return source.automationId === undefined ? (
    '-'
  ) : (
    <AutomationLink {...named} names={names} id={source.automationId} />
  )
}

// OptOutMessageLink names the message an opt-out answered by the Broadcast or the Automation that
// sent it, a link to its report.
export function OptOutMessageLink({ message, ...named }: Named & { message: OptOutMessage }) {
  if (message.broadcastId !== null) {
    return <BroadcastLink {...named} id={message.broadcastId} />
  }
  if (message.automationId !== null) {
    return <AutomationLink {...named} id={message.automationId} />
  }
  return '-'
}

function AutomationLink({ workspaceId, names, id }: Named & { id: EntityId }) {
  const automation = names.automations.find((named) => named.id === id)
  if (!automation) {
    return '-'
  }
  return (
    <AnchorLink to={automationReportRoute.to} params={{ workspaceId, automationId: id }}>
      {automation.name}
    </AnchorLink>
  )
}

function BroadcastLink({ workspaceId, names, id }: Named & { id: EntityId }) {
  const broadcast = names.broadcasts.find((named) => named.id === id)
  if (!broadcast) {
    return '-'
  }
  return (
    <AnchorLink
      to={broadcastRoutes[broadcast.channel].report}
      params={{ workspaceId, broadcastId: id }}
    >
      {broadcast.name}
    </AnchorLink>
  )
}

import type { ReactNode } from 'react'

import { SystemEventAction } from '../generated/site-orval/models.ts'
import type { BroadcastChannel, EntityId } from '../generated/site-orval/models.ts'
import { Route as activityRoute } from '../routes/workspaces/$workspaceId/activity.tsx'
import { AnchorLink } from './RouterLink.tsx'

// The Event each Channel records of an unsubscribe.
const UNSUBSCRIBED = {
  email: SystemEventAction.emailunsubscribed,
  sms: SystemEventAction.smsunsubscribed,
  telegram: SystemEventAction.telegramunsubscribed,
  // No unsubscribe is recorded on WhatsApp yet.
  whatsapp: undefined,
} as const satisfies Record<BroadcastChannel, SystemEventAction | undefined>

// UnsubscribesLink leads from a send's unsubscribe count to the people who unsubscribed: the Activity
// page filtered by the Channel's unsubscribe Event and the Broadcast or the Automation (ADR 0213).
// The count is attribution and outlives an Erasure, which anonymises the erased Contact's Events,
// so the page may list fewer rows than the count.
export function UnsubscribesLink({
  workspaceId,
  channel,
  send,
  children,
}: {
  workspaceId: string
  channel: BroadcastChannel
  send: { broadcastId: EntityId } | { automationId: EntityId }
  children: ReactNode
}): ReactNode {
  const action = UNSUBSCRIBED[channel]
  if (action === undefined) {
    return children
  }
  return (
    <AnchorLink to={activityRoute.to} params={{ workspaceId }} search={{ action, ...send }}>
      {children}
    </AnchorLink>
  )
}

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
  whatsapp: SystemEventAction.whatsappunsubscribed,
} as const satisfies Record<BroadcastChannel, SystemEventAction>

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
  return (
    <AnchorLink
      to={activityRoute.to}
      params={{ workspaceId }}
      search={{ action: UNSUBSCRIBED[channel], ...send }}
    >
      {children}
    </AnchorLink>
  )
}

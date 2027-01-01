import type { BroadcastChannel } from '../generated/site-orval/models.ts'
import { Route as emailEditRoute } from '../routes/workspaces/$workspaceId/email-broadcast-series/$broadcastSeriesId/edit.tsx'
import { Route as smsEditRoute } from '../routes/workspaces/$workspaceId/sms-broadcast-series/$broadcastSeriesId/edit.tsx'
import { Route as telegramEditRoute } from '../routes/workspaces/$workspaceId/telegram-broadcast-series/$broadcastSeriesId/edit.tsx'
import { Route as whatsAppEditRoute } from '../routes/workspaces/$workspaceId/whatsapp-broadcast-series/$broadcastSeriesId/edit.tsx'

// Where a Broadcast series of each Channel is edited (ADR 0210): every link to an editor is built from
// this table, and each takes the same params (workspaceId, broadcastSeriesId). Its page is one for
// every Channel.
export const broadcastSeriesEditRoutes = {
  email: emailEditRoute.to,
  telegram: telegramEditRoute.to,
  sms: smsEditRoute.to,
  whatsapp: whatsAppEditRoute.to,
} as const satisfies Record<BroadcastChannel, string>

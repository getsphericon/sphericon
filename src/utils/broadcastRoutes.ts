import { BroadcastChannel as zBroadcastChannel } from '../generated/site-orval/forms.ts'
import type { BroadcastChannel } from '../generated/site-orval/models.ts'
import { Route as emailEditRoute } from '../routes/workspaces/$workspaceId/email-broadcasts/$broadcastId/edit.tsx'
import { Route as emailReportRoute } from '../routes/workspaces/$workspaceId/email-broadcasts/$broadcastId/report.tsx'
import { Route as smsEditRoute } from '../routes/workspaces/$workspaceId/sms-broadcasts/$broadcastId/edit.tsx'
import { Route as smsReportRoute } from '../routes/workspaces/$workspaceId/sms-broadcasts/$broadcastId/report.tsx'
import { Route as telegramEditRoute } from '../routes/workspaces/$workspaceId/telegram-broadcasts/$broadcastId/edit.tsx'
import { Route as telegramReportRoute } from '../routes/workspaces/$workspaceId/telegram-broadcasts/$broadcastId/report.tsx'
import { Route as whatsAppEditRoute } from '../routes/workspaces/$workspaceId/whatsapp-broadcasts/$broadcastId/edit.tsx'
import { Route as whatsAppReportRoute } from '../routes/workspaces/$workspaceId/whatsapp-broadcasts/$broadcastId/report.tsx'

// Where a Broadcast of each Channel is edited and reported (ADR 0210): every link to a Broadcast's
// pages is built from this table, and each takes the same params (workspaceId, broadcastId).
export const broadcastRoutes = {
  email: { edit: emailEditRoute.to, report: emailReportRoute.to },
  telegram: { edit: telegramEditRoute.to, report: telegramReportRoute.to },
  sms: { edit: smsEditRoute.to, report: smsReportRoute.to },
  whatsapp: { edit: whatsAppEditRoute.to, report: whatsAppReportRoute.to },
} as const satisfies Record<BroadcastChannel, { edit: string; report: string }>

// The Channels a Broadcast can be made on.
export const BROADCAST_CHANNELS = zBroadcastChannel.options

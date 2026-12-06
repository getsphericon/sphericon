import type { BroadcastChannel } from '../generated/site/types.gen.ts'
import { Route as reportRoute } from '../routes/workspaces/$workspaceId/broadcasts/$broadcastId/report.tsx'
import { Route as emailEditRoute } from '../routes/workspaces/$workspaceId/broadcasts/email/$broadcastId/edit.tsx'
import { Route as smsEditRoute } from '../routes/workspaces/$workspaceId/broadcasts/sms/$broadcastId/edit.tsx'
import { Route as smsReportRoute } from '../routes/workspaces/$workspaceId/broadcasts/sms/$broadcastId/report.tsx'
import { Route as telegramEditRoute } from '../routes/workspaces/$workspaceId/broadcasts/telegram/$broadcastId/edit.tsx'
import { Route as telegramReportRoute } from '../routes/workspaces/$workspaceId/broadcasts/telegram/$broadcastId/report.tsx'

// Where a Broadcast of each Channel is edited and reported (ADR 0210): every link to a Broadcast's
// pages is built from this table, and each takes the same params (workspaceId, broadcastId). A
// Channel that moves onto routes of its own changes its entry here; email's report is still on the
// Channel-less one.
export const broadcastRoutes = {
  email: { edit: emailEditRoute.to, report: reportRoute.to },
  telegram: { edit: telegramEditRoute.to, report: telegramReportRoute.to },
  sms: { edit: smsEditRoute.to, report: smsReportRoute.to },
} as const satisfies Record<BroadcastChannel, { edit: string; report: string }>

import { SiteAnalyticsChannel as zSiteAnalyticsChannel } from '../generated/site-orval/forms.ts'
import type { SiteAnalyticsChannel } from '../generated/site-orval/models.ts'
import { Route as emailReportRoute } from '../routes/workspaces/$workspaceId/analytics/email/index.tsx'
import { Route as smsReportRoute } from '../routes/workspaces/$workspaceId/analytics/sms.tsx'
import { Route as telegramReportRoute } from '../routes/workspaces/$workspaceId/analytics/telegram.tsx'
import { Route as whatsAppReportRoute } from '../routes/workspaces/$workspaceId/analytics/whatsapp.tsx'

// The report of each Channel the analytics report on (ADR 0211): a Channel the contract gains fails
// the type until its report is here. It holds the routes, whose paths are read once the route tree
// is built, not when this module loads.
export const analyticsReportRoutes = {
  email: emailReportRoute,
  telegram: telegramReportRoute,
  sms: smsReportRoute,
  whatsapp: whatsAppReportRoute,
} as const satisfies Record<SiteAnalyticsChannel, { to: string }>

// The Channels the analytics report on, in the contract's order (email, Telegram, SMS, WhatsApp): the
// order of the navigation's reports.
export const analyticsChannels = zSiteAnalyticsChannel.options

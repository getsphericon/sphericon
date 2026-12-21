import { SiteAnalyticsChannel as zSiteAnalyticsChannel } from '../generated/site-orval/forms.ts'
import type {
  SiteAnalyticsChannel,
  SiteIntegrationResource,
} from '../generated/site-orval/models.ts'
import { Route as emailReportRoute } from '../routes/workspaces/$workspaceId/analytics/email/index.tsx'
import { Route as smsReportRoute } from '../routes/workspaces/$workspaceId/analytics/sms.tsx'
import { Route as telegramReportRoute } from '../routes/workspaces/$workspaceId/analytics/telegram.tsx'

// The report of each Channel the analytics report on (ADR 0211): a Channel the contract gains fails
// the type until its report is here. It holds the routes, whose paths are read once the route tree
// is built, not when this module loads.
export const analyticsReportRoutes = {
  email: emailReportRoute,
  telegram: telegramReportRoute,
  sms: smsReportRoute,
} as const satisfies Record<SiteAnalyticsChannel, { to: string }>

// The Channels the analytics report on, in the contract's order (email, Telegram, SMS): the order of
// the navigation's reports and of the landing's pick.
export const analyticsChannels = zSiteAnalyticsChannel.options

// landingChannel is the Channel whose report the analytics section opens on: the first, in the
// contract's order (email, Telegram, SMS), that has an enabled Integration, and email when none
// has. The list holds no deleted Integration.
export function landingChannel(
  integrations: readonly Pick<SiteIntegrationResource, 'channel' | 'enabled'>[],
): SiteAnalyticsChannel {
  const used = analyticsChannels.find((channel) =>
    integrations.some((integration) => integration.enabled && integration.channel === channel),
  )
  return used ?? 'email'
}

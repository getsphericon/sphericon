import type { TFunction } from 'i18next'

import type { IntegrationChannel } from '../generated/site/types.gen.ts'

// How each Channel's analytics report is named: its navigation entry (name) and its page title and
// browser tab (title). A full record of the Channel, so a new Channel is named here before its
// report is listed (ADR 0211).
export const analyticsChannels: Record<
  IntegrationChannel,
  { name: (t: TFunction) => string; title: (t: TFunction) => string }
> = {
  email: {
    name: (t) => t(($) => $.analytics.channels.email.name),
    title: (t) => t(($) => $.analytics.channels.email.title),
  },
  telegram: {
    name: (t) => t(($) => $.analytics.channels.telegram.name),
    title: (t) => t(($) => $.analytics.channels.telegram.title),
  },
  sms: {
    name: (t) => t(($) => $.analytics.channels.sms.name),
    title: (t) => t(($) => $.analytics.channels.sms.title),
  },
}

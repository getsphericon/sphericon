import { useTranslation } from 'react-i18next'

import type { SiteAnalyticsChannel } from '../generated/site-orval/models.ts'

// The names of the Channels the analytics report on, one per Channel: a Channel the contract gains
// fails the type until it is named here. The navigation, the reports and a looked-up address's
// standing refusals read them alike.
export function useAnalyticsChannelNames(): Record<SiteAnalyticsChannel, string> {
  const { t } = useTranslation()
  return {
    email: t(($) => $.analytics.channels.email),
    telegram: t(($) => $.analytics.channels.telegram),
    sms: t(($) => $.analytics.channels.sms),
    whatsapp: t(($) => $.analytics.channels.whatsapp),
  }
}

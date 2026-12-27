import { useTranslation } from 'react-i18next'

import type { IntegrationChannel } from '../../generated/site-orval/models.ts'

export function useChannelLabels(): Record<IntegrationChannel, string> {
  const { t } = useTranslation()
  return {
    email: t(($) => $.settings.integrations.channels.email),
    sms: t(($) => $.settings.integrations.channels.sms),
    telegram: t(($) => $.settings.integrations.channels.telegram),
    whatsapp: t(($) => $.settings.integrations.channels.whatsapp),
  }
}

// The Channels as setting up a sender titles them: the one of the Telegram bots is Messengers.
export function useSenderChannelTitles(): Record<IntegrationChannel, string> {
  const { t } = useTranslation()
  return { ...useChannelLabels(), telegram: t(($) => $.settings.sendingProviders.messengers) }
}

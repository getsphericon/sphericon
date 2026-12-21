import { useTranslation } from 'react-i18next'

import type { IntegrationChannel } from '../../../generated/site-orval/models.ts'

export function useChannelLabels(): Record<IntegrationChannel, string> {
  const { t } = useTranslation()
  return {
    email: t(($) => $.settings.integrations.channels.email),
    sms: t(($) => $.settings.integrations.channels.sms),
    telegram: t(($) => $.settings.integrations.channels.telegram),
  }
}

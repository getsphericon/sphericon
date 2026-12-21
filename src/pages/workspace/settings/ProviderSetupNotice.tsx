import { Alert } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { useUnsupportedMessage } from '../../../components/sending-setup/UnsupportedMessage.tsx'
import type { SiteProviderCatalogEntry } from '../../../generated/site-orval/models.ts'

export function ProviderSetupNotice({
  entry,
  eventSource = false,
}: {
  entry: SiteProviderCatalogEntry | undefined
  eventSource?: boolean
}) {
  const { t } = useTranslation()
  const unsupported = useUnsupportedMessage()
  const setup = eventSource ? entry?.eventSourceSetup : entry?.setup

  if (setup === 'oauth' || setup === 'accountSchema') {
    return <Alert>{t(($) => $.settings.sendingProviders.connect.forbidden)}</Alert>
  }
  if (setup === 'eventSource' || setup === 'guideOnly') {
    return null
  }
  if (setup === 'unsupportedProvider') {
    return <Alert>{unsupported(entry?.unsupported, 'long')}</Alert>
  }
  if (setup === 'oauthNotConfigured') {
    return <Alert>{t(($) => $.settings.store.oauthNotConfigured)}</Alert>
  }
  if (setup === 'executorUnavailable' && !eventSource) {
    return <Alert>{t(($) => $.settings.store.executorUnavailable)}</Alert>
  }
  if (setup === 'upgradeRequired') {
    return <Alert>{t(($) => $.settings.providerCatalog.upgradeRequired)}</Alert>
  }
  return (
    <Alert>
      {eventSource
        ? t(($) => $.settings.eventSources.executorUnavailable)
        : t(($) => $.settings.store.setupUnavailable)}
    </Alert>
  )
}

import { Alert } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { useUnsupportedMessage } from '../../../components/sending-setup/UnsupportedMessage.tsx'
import type {
  ProviderSetup,
  SiteProviderCatalogEntry,
} from '../../../generated/site-orval/models.ts'

// What asks why a Provider cannot be set up: a Connection to it, or an Event source input.
type SetupTask = 'connection' | 'eventSource'

export function ProviderSetupNotice({
  entry,
  task,
}: {
  entry: SiteProviderCatalogEntry | undefined
  task: SetupTask
}) {
  return <Alert>{useSetupAnswer(entry, task)}</Alert>
}

function useSetupAnswer(entry: SiteProviderCatalogEntry | undefined, task: SetupTask) {
  const { t } = useTranslation()
  const unsupported = useUnsupportedMessage()
  const unavailable = {
    connection: t(($) => $.settings.store.setupUnavailable),
    eventSource: t(($) => $.settings.eventSources.executorUnavailable),
  }[task]
  // A Provider that offers no Event source says nothing of one.
  const noEventSource = t(($) => $.settings.eventSources.platformNotFound)
  const forbidden = t(($) => $.settings.providerCatalog.forbidden)
  const forEventSource = task === 'eventSource'

  const setup = forEventSource ? entry?.eventSourceSetup : entry?.setup
  if (!setup) {
    return forEventSource && entry ? noEventSource : unavailable
  }
  const answers: Record<ProviderSetup, string> = {
    oauth: forbidden,
    accountSchema: forbidden,
    // An Event source that is set up and still refused is refused for the role.
    eventSource: forEventSource ? forbidden : unavailable,
    guideOnly: forEventSource ? noEventSource : unavailable,
    unsupportedProvider: unsupported(entry?.unsupported, 'long'),
    oauthNotConfigured: t(($) => $.settings.store.oauthNotConfigured),
    upgradeRequired: t(($) => $.settings.providerCatalog.upgradeRequired),
    executorUnavailable: forEventSource
      ? unavailable
      : t(($) => $.settings.store.executorUnavailable),
    unavailable,
    executorUnconfigured: unavailable,
    restricted: unavailable,
    retired: unavailable,
  }
  return answers[setup]
}

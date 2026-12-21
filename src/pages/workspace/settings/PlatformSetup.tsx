import { Code, Stack, Text, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { CopyField } from '../../../components/CopyField.tsx'
import { ProviderGuide } from '../../../components/ProviderGuide.tsx'
import type { SiteProviderCatalogEntry } from '../../../generated/site-orval/models.ts'

const absoluteURL = (path: string) => new URL(path, window.location.origin).href

export function PlatformSetup({
  entry,
  keyPrefix = null,
}: {
  entry: SiteProviderCatalogEntry | undefined
  keyPrefix?: string | null
}) {
  const { t } = useTranslation()
  const paths = entry?.eventSourcePaths
  return (
    <>
      <Stack gap="xs">
        <Title order={2} size="h4">
          {t(($) => $.settings.eventSources.authentication)}
        </Title>
        {paths && (
          <CopyField
            label={t(($) => $.settings.eventSources.url)}
            description={
              keyPrefix === null
                ? undefined
                : t(($) => $.settings.eventSources.keyPrefix, { prefix: keyPrefix })
            }
            value={absoluteURL(paths.delivery)}
          />
        )}
        <Text variant="description">{t(($) => $.settings.eventSources.manageRequired)}</Text>
        <Text size="sm">
          <Code>{'Authorization: Bearer <key>'}</Code>
        </Text>
      </Stack>
      {paths && (
        <Stack gap="xs">
          <Title order={2} size="h4">
            {t(($) => $.settings.eventSources.testSetup)}
          </Title>
          <CopyField
            label={t(($) => $.settings.eventSources.testAuthenticationUrl)}
            description={t(($) => $.settings.eventSources.testAuthenticationDescription)}
            value={absoluteURL(paths.testAuth)}
          />
          <CopyField
            label={t(($) => $.settings.eventSources.testDeliveryUrl)}
            description={t(($) => $.settings.eventSources.testDeliveryDescription)}
            value={absoluteURL(paths.testDelivery)}
          />
          <Text variant="description">{t(($) => $.settings.eventSources.catalogTestDelivery)}</Text>
          <Text variant="description">{t(($) => $.settings.eventSources.sampleOnLiveUrl)}</Text>
          <Text variant="description">{t(($) => $.settings.eventSources.switchGuide)}</Text>
        </Stack>
      )}
      <ProviderGuide
        entry={entry}
        fallback={t(($) => $.settings.eventSources.description)}
        linkLabel={t(($) => $.settings.eventSources.setupGuide, {
          platform: entry?.displayName ?? '',
        })}
      />
    </>
  )
}

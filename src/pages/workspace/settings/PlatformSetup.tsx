import { Code, Stack, Text, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { CopyField } from '../../../components/CopyField.tsx'
import { ProviderGuide } from '../../../components/ProviderGuide.tsx'
import type { SiteProviderCatalogEntry } from '../../../generated/site-orval/models.ts'

const absoluteURL = (path: string) => new URL(path, window.location.origin).href

export function PlatformTestEndpoints({
  paths,
}: {
  paths: NonNullable<SiteProviderCatalogEntry['eventSourcePaths']>
}) {
  const { t } = useTranslation()
  return (
    <>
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
    </>
  )
}

export function PlatformSetup({ entry }: { entry: SiteProviderCatalogEntry | undefined }) {
  const { t } = useTranslation()
  const paths = entry?.eventSourcePaths
  return (
    <>
      <Stack gap="xs">
        <Title order={2}>{t(($) => $.settings.eventSources.authentication)}</Title>
        {paths && (
          <CopyField
            label={t(($) => $.settings.eventSources.url)}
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
          <Title order={2}>{t(($) => $.settings.eventSources.testSetup)}</Title>
          <PlatformTestEndpoints paths={paths} />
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

import { Anchor, Code, Stack, Text, Title } from '@mantine/core'
import { Trans, useTranslation } from 'react-i18next'

import { CopyField } from '../../../components/CopyField.tsx'
import { ProviderGuide } from '../../../components/ProviderGuide.tsx'
import type { SiteProviderCatalogEntry } from '../../../generated/site-orval/models.ts'
import { docsLink } from '../../../utils/docs.ts'

export function PlatformTestEndpoints({
  urls,
}: {
  urls: NonNullable<SiteProviderCatalogEntry['eventSourceUrls']>
}) {
  const { t } = useTranslation()
  return (
    <>
      <CopyField
        label={t(($) => $.settings.eventSources.testAuthenticationUrl)}
        description={t(($) => $.settings.eventSources.testAuthenticationDescription)}
        value={urls.testAuth}
      />
      <CopyField
        label={t(($) => $.settings.eventSources.testDeliveryUrl)}
        description={t(($) => $.settings.eventSources.testDeliveryDescription)}
        value={urls.testDelivery}
      />
    </>
  )
}

export function PlatformSetup({ entry }: { entry: SiteProviderCatalogEntry | undefined }) {
  const { t } = useTranslation()
  const urls = entry?.eventSourceUrls
  return (
    <>
      <Stack gap="xs">
        <Title order={2}>{t(($) => $.settings.eventSources.authentication)}</Title>
        {urls && <CopyField label={t(($) => $.settings.eventSources.url)} value={urls.delivery} />}
        <Text variant="description">{t(($) => $.settings.eventSources.manageRequired)}</Text>
        <Text size="sm">
          <Code>{'Authorization: Bearer <key>'}</Code>
        </Text>
      </Stack>
      {urls && (
        <Stack gap="xs">
          <Title order={2}>{t(($) => $.settings.eventSources.testSetup)}</Title>
          <PlatformTestEndpoints urls={urls} />
          <Text variant="description">{t(($) => $.settings.eventSources.catalogTestDelivery)}</Text>
          <Text variant="description">{t(($) => $.settings.eventSources.sampleOnLiveUrl)}</Text>
          <Text variant="description">{t(($) => $.settings.eventSources.switchGuide)}</Text>
        </Stack>
      )}
      <Stack gap="xs" align="flex-start">
        <Title order={2}>{t(($) => $.settings.eventSources.verifiedAddressTitle)}</Title>
        <Text>
          <Trans
            t={t}
            i18nKey={($) => $.settings.eventSources.verifiedAddress}
            components={{ code: <Code />, strong: <strong /> }}
          />
        </Text>
        <Anchor href={docsLink('guide-verified-address')} target="_blank" rel="noreferrer">
          {t(($) => $.guides['guide-verified-address'])}
        </Anchor>
      </Stack>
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

import { Anchor, Code, Stack, Tabs, Text, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { CopyField } from '../../../components/CopyField.tsx'
import type { SiteProviderCatalogEntry } from '../../../generated/site/types.gen.ts'

export function PlatformSetup({
  platform,
  entry,
  keyPrefix = null,
}: {
  platform: string
  entry: SiteProviderCatalogEntry | undefined
  keyPrefix?: string | null
}) {
  const { t } = useTranslation()
  const sourceUrl = `${window.location.origin}/sources/${encodeURIComponent(platform)}`
  // An adapter can append a "Catalog destination:" section to its plain-text webhook
  // instructions when that destination uses the same payload and bearer authorization.
  const [manual, catalog] = (entry?.setupInstructions ?? '').split(
    /\r?\nCatalog destination:[ \t]*/,
    2,
  )
  const instructions = (
    <Stack gap="xs">
      <Text variant="description">
        {manual?.trim() || t(($) => $.settings.eventSources.description)}
      </Text>
      {entry?.documentationUrl && (
        <Anchor href={entry.documentationUrl} target="_blank" rel="noreferrer" size="sm">
          {t(($) => $.settings.eventSources.setupGuide, { platform: entry.displayName })}
        </Anchor>
      )}
    </Stack>
  )
  return (
    <>
      <Stack gap="xs">
        <Title order={2} size="h4">
          {t(($) => $.settings.eventSources.authentication)}
        </Title>
        <CopyField
          label={t(($) => $.settings.eventSources.url)}
          description={
            keyPrefix === null
              ? undefined
              : t(($) => $.settings.eventSources.keyPrefix, { prefix: keyPrefix })
          }
          value={sourceUrl}
        />
        <Text variant="description">{t(($) => $.settings.eventSources.manageRequired)}</Text>
        <Text size="sm">
          <Code>{'Authorization: Bearer <key>'}</Code>
        </Text>
      </Stack>
      <Stack gap="xs">
        <Title order={2} size="h4">
          {t(($) => $.settings.eventSources.testSetup)}
        </Title>
        <CopyField
          label={t(($) => $.settings.eventSources.testAuthenticationUrl)}
          description={t(($) => $.settings.eventSources.testAuthenticationDescription)}
          value={`${sourceUrl}/test-auth`}
        />
        <CopyField
          label={t(($) => $.settings.eventSources.testDeliveryUrl)}
          description={t(($) => $.settings.eventSources.testDeliveryDescription)}
          value={`${sourceUrl}/test`}
        />
        <Text variant="description">{t(($) => $.settings.eventSources.sampleOnLiveUrl)}</Text>
      </Stack>
      {catalog?.trim() ? (
        <Stack gap="xs">
          <Tabs defaultValue="manual">
            <Tabs.List aria-label={t(($) => $.settings.eventSources.setupGuides)}>
              <Tabs.Tab value="manual">{t(($) => $.settings.eventSources.manualWebhook)}</Tabs.Tab>
              <Tabs.Tab value="catalog">
                {t(($) => $.settings.eventSources.catalogDestination)}
              </Tabs.Tab>
            </Tabs.List>
            <Tabs.Panel value="manual" pt="sm">
              {instructions}
            </Tabs.Panel>
            <Tabs.Panel value="catalog" pt="sm">
              <Stack gap="xs">
                <Text variant="description">{catalog.trim()}</Text>
                <Text variant="description">
                  {t(($) => $.settings.eventSources.catalogTestDelivery)}
                </Text>
              </Stack>
            </Tabs.Panel>
          </Tabs>
          <Text variant="description">{t(($) => $.settings.eventSources.switchGuide)}</Text>
        </Stack>
      ) : (
        instructions
      )}
    </>
  )
}

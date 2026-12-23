import { Anchor, Stack, Tabs, Text, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { SiteProviderCatalogEntry } from '../generated/site-orval/models.ts'

export function ProviderGuide({
  entry,
  fallback,
  linkLabel,
  order = 2,
}: {
  entry: SiteProviderCatalogEntry | undefined
  fallback?: string
  linkLabel?: string
  // The level of the guide's heading: 3 where the guide stands under a section's own.
  order?: 2 | 3
}) {
  const { t } = useTranslation()
  const sections = entry?.setupSections ?? []
  const intro = entry?.setupInstructions || (sections.length === 0 ? fallback : undefined)

  if (!intro && sections.length === 0 && !entry?.documentationUrl) {
    return null
  }

  return (
    <Stack gap="xs">
      {intro && <Text variant="description">{intro}</Text>}
      {sections.length === 1 && sections[0] && (
        <Stack gap="xs">
          <Title order={order}>{sections[0].title}</Title>
          <Text variant="description">{sections[0].body}</Text>
        </Stack>
      )}
      {sections.length > 1 && (
        <Tabs defaultValue="0" key={entry?.providerId}>
          <Tabs.List aria-label={t(($) => $.settings.eventSources.setupGuides)}>
            {sections.map(({ title, body }, index) => (
              <Tabs.Tab key={JSON.stringify([title, body])} value={String(index)}>
                {title}
              </Tabs.Tab>
            ))}
          </Tabs.List>
          {sections.map(({ title, body }, index) => (
            <Tabs.Panel key={JSON.stringify([title, body])} value={String(index)} pt="sm">
              <Text variant="description">{body}</Text>
            </Tabs.Panel>
          ))}
        </Tabs>
      )}
      {entry?.documentationUrl && (
        <Anchor href={entry.documentationUrl} target="_blank" rel="noreferrer" size="sm">
          {linkLabel ??
            t(($) => $.settings.connections.setupGuide, { provider: entry.displayName })}
        </Anchor>
      )}
    </Stack>
  )
}

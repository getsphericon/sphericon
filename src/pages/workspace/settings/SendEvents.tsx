import { Anchor, Box, Group, Text, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { docsLink } from '../../../utils/docs.ts'

// SendEvents links the SDKs that send events from the customer's own code, past the site tracker.
export function SendEvents() {
  const { t } = useTranslation()
  const links = [
    { href: docsLink('sdk-analytics'), label: t(($) => $.settings.browserSdkLink) },
    {
      href: docsLink('sdk-node'),
      label: t(($) => $.settings.nodeSdkLink),
    },
    { href: docsLink('sdk-go'), label: 'Go' },
    { href: docsLink('sdk-java'), label: 'Java' },
    { href: docsLink('sdk-csharp'), label: 'C#' },
    { href: docsLink('sdk-python'), label: 'Python' },
    { href: docsLink('sdk-php'), label: 'PHP' },
    { href: docsLink('sdk-ruby'), label: 'Ruby' },
  ]

  return (
    <Box>
      <Title order={4} mb="xs">
        {t(($) => $.settings.sendEventsTitle)}
      </Title>
      <Text variant="description" c="dimmed" size="sm" mb="sm">
        {t(($) => $.settings.sendEventsDescription)}
      </Text>
      <Group gap="md">
        {links.map((link) => (
          <Anchor key={link.href} href={link.href} target="_blank" rel="noreferrer" size="sm">
            {link.label}
          </Anchor>
        ))}
      </Group>
    </Box>
  )
}

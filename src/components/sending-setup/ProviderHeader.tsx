import { Badge, Group, Stack, Text, Title } from '@mantine/core'
import { IconMail, IconPlug } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import type { SiteProviderCatalogEntry } from '../../generated/site-orval/models.ts'
import { useProviderEntry } from '../../hooks/useProviderEntry.ts'
import { ProviderGuide } from '../ProviderGuide.tsx'
import { ProviderLogo } from '../ProviderLogo.tsx'
import { SetupGuideLink } from './SetupGuideLink.tsx'

// The Provider a step of the setup is about: its mark, name and guide, over what it does.
export function ProviderHeader({
  workspaceId,
  providerId,
}: {
  workspaceId: string
  providerId: string
}) {
  const provider = useProviderEntry(workspaceId, providerId)
  return provider ? (
    <Group gap="sm" wrap="nowrap" align="start">
      <SendingProviderLogo provider={provider} workspaceId={workspaceId} />
      <Stack gap={4} flex={1}>
        <Group justify="space-between" gap="xs">
          <Group gap="xs">
            <Title order={3}>{provider.displayName}</Title>
            <BetaBadge provider={provider} />
          </Group>
          <SetupGuideLink provider={provider} />
        </Group>
        {provider.description && (
          <Text variant="description" size="sm" c="dimmed">
            {provider.description}
          </Text>
        )}
      </Stack>
    </Group>
  ) : null
}

function BetaBadge({ provider }: { provider: SiteProviderCatalogEntry }) {
  const { t } = useTranslation()
  return provider.maturity === 'beta' ? (
    <Badge variant="light" color="gray">
      {t(($) => $.settings.providerCatalog.beta)}
    </Badge>
  ) : null
}

// What follows the header of a page of an account: the Provider's name, maturity, guide and
// description. The page's own heading names the account and carries the Provider's logo.
export function ProviderAbout({ provider }: { provider: SiteProviderCatalogEntry }) {
  return (
    <Stack gap={4}>
      <Group gap="xs">
        <Text variant="strong">{provider.displayName}</Text>
        <BetaBadge provider={provider} />
      </Group>
      {provider.description && (
        <Text variant="description" size="sm" c="dimmed">
          {provider.description}
        </Text>
      )}
      <ProviderGuide entry={provider} />
    </Stack>
  )
}

export function SendingProviderLogo({
  provider,
  workspaceId,
  size,
}: {
  provider: SiteProviderCatalogEntry
  workspaceId: string
  // In pixels, less in a table's row than in a header.
  size?: number
}) {
  return (
    <ProviderLogo
      entry={provider}
      workspaceId={workspaceId}
      fallbackIcon={provider.capabilities.includes('emailSend') ? IconMail : IconPlug}
      {...(size !== undefined && { size })}
    />
  )
}

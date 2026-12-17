import { Avatar, Badge, Group, Stack, Text, Title } from '@mantine/core'
import { IconInbox, IconMail, IconPlug } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { siteConnectionsCatalogOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteProviderCatalogEntry } from '../../generated/site/types.gen.ts'
import { ProviderLogo } from '../ProviderLogo.tsx'
import { SetupGuideLink } from './SetupGuideLink.tsx'

// The Provider a step of the setup is about: its mark, name and guide, over what it does or, once an
// account is chosen, the account's name.
export function ProviderHeader({
  workspaceId,
  providerId,
  accountName,
}: {
  workspaceId: string
  providerId: string | undefined
  accountName?: string
}) {
  const { t } = useTranslation()
  const catalog = useQuery(siteConnectionsCatalogOptions({ path: { workspaceId } }))
  const provider = catalog.data?.find((entry) => entry.providerId === providerId)
  return provider ? (
    <SetupHeader
      logo={<SendingProviderLogo provider={provider} workspaceId={workspaceId} />}
      name={provider.displayName}
      badge={
        provider.maturity === 'beta' && (
          <Badge variant="light" color="gray">
            {t(($) => $.settings.providerCatalog.beta)}
          </Badge>
        )
      }
      guide={<SetupGuideLink workspaceId={workspaceId} providerId={provider.providerId} />}
      note={accountName ?? provider.description}
    />
  ) : null
}

function SetupHeader({
  logo,
  name,
  badge,
  guide,
  note,
}: {
  logo: ReactNode
  name: string
  badge?: ReactNode
  guide?: ReactNode
  note: string
}) {
  return (
    <Group gap="sm" wrap="nowrap" align="start">
      {logo}
      <Stack gap={4} flex={1}>
        <Group justify="space-between" gap="xs">
          <Group gap="xs">
            <Title order={3}>{name}</Title>
            {badge}
          </Group>
          {guide}
        </Group>
        {note && (
          <Text variant="description" size="sm" c="dimmed">
            {note}
          </Text>
        )}
      </Stack>
    </Group>
  )
}

// What follows the header of a page of an account: the Provider's name, maturity, guide and
// description. The page's own heading names the account and carries the Provider's logo.
export function ProviderAbout({
  workspaceId,
  provider,
}: {
  workspaceId: string
  provider: SiteProviderCatalogEntry
}) {
  const { t } = useTranslation()
  return (
    <Stack gap={4}>
      <Group gap="xs">
        <Text fw={500}>{provider.displayName}</Text>
        {provider.maturity === 'beta' && (
          <Badge variant="light" color="gray">
            {t(($) => $.settings.providerCatalog.beta)}
          </Badge>
        )}
        <SetupGuideLink workspaceId={workspaceId} providerId={provider.providerId} />
      </Group>
      {provider.description && (
        <Text variant="description" size="sm" c="dimmed">
          {provider.description}
        </Text>
      )}
    </Stack>
  )
}

export function TestInboxLogo() {
  return (
    <Avatar aria-hidden size={32} radius="sm" color="gray">
      <IconInbox size={20} />
    </Avatar>
  )
}

export function SendingProviderLogo({
  provider,
  workspaceId,
}: {
  provider: SiteProviderCatalogEntry
  workspaceId: string
}) {
  // Without iconUrl: a remote icon loads through a button of its own, which a choice, itself a
  // button, cannot hold.
  const { displayName, logoHash } = provider
  return (
    <ProviderLogo
      entry={{ displayName, logoHash }}
      workspaceId={workspaceId}
      fallbackIcon={provider.setup === 'smtp' ? IconMail : IconPlug}
    />
  )
}

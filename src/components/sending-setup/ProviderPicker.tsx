import { Group, Paper, SimpleGrid, Stack, Tabs, Text, Title, UnstyledButton } from '@mantine/core'
import { useId } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import type {
  IntegrationChannel,
  SiteProviderCatalogEntry,
} from '../../generated/site/types.gen.ts'
import { SendingProviderLogo, TestInboxLogo } from './ProviderHeader.tsx'

// ProviderPicker offers the providers of each Channel on a tab of its own, or under a heading when
// there is one Channel to choose from.
export function ProviderPicker({
  workspaceId,
  providers,
  channels,
  includeInbox,
  tab,
  onTabChange,
  onSelect,
  onSelectInbox,
}: {
  workspaceId: string
  providers: { provider: SiteProviderCatalogEntry; channel: IntegrationChannel }[]
  channels: readonly IntegrationChannel[]
  includeInbox: boolean
  tab: string | null
  onTabChange: (tab: string | null) => void
  onSelect: (providerId: string) => void
  onSelectInbox: () => void
}) {
  const { t } = useTranslation()
  const channelLabels: Record<IntegrationChannel, string> = {
    email: t(($) => $.settings.integrations.channels.email),
    sms: t(($) => $.settings.integrations.channels.sms),
    telegram: t(($) => $.settings.sendingProviders.messengers),
  }
  const groups = channels
    .map((kind) => ({
      kind,
      offers: providers.filter((entry) => entry.channel === kind),
      showInbox: kind === 'email' && includeInbox,
    }))
    .filter(({ offers, showInbox }) => showInbox || offers.length > 0)
  const [firstGroup] = groups
  if (!firstGroup) {
    return <Text>{t(($) => $.settings.sendingProviders.noAvailableProviders)}</Text>
  }

  const choicesOf = ({ offers, showInbox }: (typeof groups)[number]) => (
    <SimpleGrid cols={{ base: 1, sm: 2 }} spacing="sm">
      {offers.map(({ provider }) => (
        <ProviderChoice
          key={provider.providerId}
          logo={<SendingProviderLogo provider={provider} workspaceId={workspaceId} />}
          name={provider.displayName}
          description={provider.description}
          onClick={() => onSelect(provider.providerId)}
        />
      ))}
      {showInbox && (
        <ProviderChoice
          logo={<TestInboxLogo />}
          name={t(($) => $.settings.integrations.providers.inbox)}
          description={t(($) => $.settings.integrations.providers.inboxHint)}
          onClick={onSelectInbox}
        />
      )}
    </SimpleGrid>
  )

  if (groups.length === 1) {
    return (
      <Stack gap="xs">
        <Title order={3}>{channelLabels[firstGroup.kind]}</Title>
        {choicesOf(firstGroup)}
      </Stack>
    )
  }

  return (
    <Tabs value={tab ?? firstGroup.kind} onChange={onTabChange} keepMounted={false}>
      <Tabs.List aria-label={t(($) => $.settings.sendingProviders.channel)}>
        {groups.map(({ kind }) => (
          <Tabs.Tab key={kind} value={kind}>
            {channelLabels[kind]}
          </Tabs.Tab>
        ))}
      </Tabs.List>
      {groups.map((group) => (
        <Tabs.Panel key={group.kind} value={group.kind} pt="md">
          {choicesOf(group)}
        </Tabs.Panel>
      ))}
    </Tabs>
  )
}

function ProviderChoice({
  logo,
  name,
  description,
  onClick,
}: {
  logo: ReactNode
  name: string
  description: string
  onClick: () => void
}) {
  const id = useId()
  return (
    <UnstyledButton
      onClick={onClick}
      aria-labelledby={`${id}-name`}
      aria-describedby={description ? `${id}-description` : undefined}
    >
      <Paper withBorder p="sm" h="100%">
        <Group gap="sm" wrap="nowrap" align="start">
          {logo}
          <Stack gap={4}>
            <Text id={`${id}-name`} fw={500}>
              {name}
            </Text>
            {description && (
              <Text id={`${id}-description`} size="sm" c="dimmed" lineClamp={3}>
                {description}
              </Text>
            )}
          </Stack>
        </Group>
      </Paper>
    </UnstyledButton>
  )
}
